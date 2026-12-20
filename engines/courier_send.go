// engines: sends a saved courier booking to the courier itself, with the order's address, weight and COD.

package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Item 556.2 (ask 556: "Need Shipping provider integration ... bulk").
//
// Until now Book on the Ship page saved a booking with our own number and no
// screen ever sent one to Delhivery or Shiprocket, even with their keys saved.
// SendBookingToCourier is that missing step, used by Process and by Book: a
// booking whose courier is connected is booked there and takes the courier's
// own AWB. A courier with no connection keeps our number, as before (376.1).
// AllocateCourierAWB still does the booking, so nothing is booked twice.

// SettingDefaultParcelGrams is the weight sent for a box nobody weighed.
const SettingDefaultParcelGrams = "oms.default_parcel_grams"

func init() {
	least, most := 1.0, 100000.0
	RegisterSetting(SettingDefinition{Key: SettingDefaultParcelGrams, Module: "OMS", Label: "Parcel weight when not weighed",
		Type: SettingTypeInt, Default: "500", Unit: "grams", Min: &least, Max: &most,
		Description: "Sent to the courier for a box packed without a weight."})
}

// CourierShipmentCreator is a courier that holds a shipment of its own before
// it gives an AWB (Shiprocket). CreateShipment returns that shipment's id.
type CourierShipmentCreator interface {
	CreateShipment(ctx context.Context, cred map[string]string, req CourierShipmentRequest, order map[string]interface{}, lines []CourierShipmentLine) (string, error)
}

// CourierShipmentLine is one item of the box, as a courier wants it.
type CourierShipmentLine struct {
	SKU   string
	Name  string
	Qty   int
	Price float64
}

// SendBookingToCourier books a saved booking at its courier when that courier
// is connected here. Nothing to do is not an error: an unconnected courier, or
// a booking the courier already has.
func SendBookingToCourier(ctx context.Context, tenantID, bookingID string) error {
	schema, data, _, err := fetchLogisticsBooking(tenantID, bookingID)
	if err != nil {
		return err
	}
	// 598.1: an AWB typed by hand was booked at the courier already.
	if courierDataString(data, "provider_awb") != "" || courierDataString(data, "courier_cancelled_at") != "" || data["awb_by_hand"] == true {
		return nil
	}
	carrier := courierDataString(data, "carrier")
	if strings.EqualFold(carrier, EasyShipCarrier) {
		_, err := BookEasyShip(ctx, tenantID, bookingID)
		return err
	}
	adapter, err := courierAdapter(carrier)
	if err != nil {
		return nil // not a courier this app connects to
	}
	if has, err := HasChannelCredential(tenantID, courierCredentialCode(carrier)); err != nil || !has {
		return err
	}
	// The reason it was refused stays on the booking, so Make manifest can offer
	// Send again; it goes once the courier takes the parcel.
	err = sendToConnectedCourier(ctx, tenantID, schema, carrier, bookingID, adapter, data)
	was := courierDataString(data, "courier_send_error")
	if err != nil {
		_ = mergeDocData(schema, "LogisticsBooking", bookingID, map[string]interface{}{"courier_send_error": err.Error()})
	} else if was != "" {
		_ = mergeDocData(schema, "LogisticsBooking", bookingID, map[string]interface{}{"courier_send_error": ""})
	}
	return err
}

func sendToConnectedCourier(ctx context.Context, tenantID, schema, carrier, bookingID string, adapter CourierAdapter, data map[string]interface{}) error {
	req, order, lines, err := courierRequestFor(tenantID, schema, data)
	if err != nil {
		return err
	}
	if creator, ok := adapter.(CourierShipmentCreator); ok && courierDataString(data, "remote_shipment_id") == "" {
		cred, err := courierCredentials(tenantID, carrier)
		if err != nil {
			return err
		}
		req.BookingID = bookingID
		shipment, err := creator.CreateShipment(ctx, cred, req, order, lines)
		if err != nil {
			return err
		}
		// Kept before the AWB is asked for, so a retry uses this shipment.
		if err := mergeDocData(schema, "LogisticsBooking", bookingID, map[string]interface{}{"remote_shipment_id": shipment}); err != nil {
			return err
		}
		req.RemoteShipmentID = shipment
	}
	_, err = AllocateCourierAWB(ctx, tenantID, carrier, bookingID, req)
	return err
}

// courierRequestFor builds the shipment from the order, the box and its bill.
// COD asks for what the bill says is payable; a paid order asks for nothing.
func courierRequestFor(tenantID, schema string, booking map[string]interface{}) (CourierShipmentRequest, map[string]interface{}, []CourierShipmentLine, error) {
	req := CourierShipmentRequest{DestinationPincode: courierDataString(booking, "destination_pincode")}
	_, order, err := fetchSalesOrder(tenantID, courierDataString(booking, "order_id"))
	if err != nil {
		return req, nil, nil, err
	}
	req.OrderID = courierDataString(booking, "order_id")
	req.RecipientName = strField(order, "customer_name")
	req.RecipientPhone = strField(order, "customer_phone")
	req.RecipientAddress = ShippingAddressText(order)
	if req.DestinationPincode == "" {
		req.DestinationPincode = orderPincode(order)
	}
	for _, need := range []struct{ value, what string }{
		{req.RecipientName, "the customer's name"}, {req.RecipientPhone, "a phone number"},
		{req.RecipientAddress, "a delivery address"}, {req.DestinationPincode, "a delivery PIN code"},
	} {
		if strings.TrimSpace(need.value) == "" {
			return req, nil, nil, &ValidationError{Code: "GLOBAL-0001", SubFor: "SalesOrder", Message: "The order has no " + strings.TrimPrefix(strings.TrimPrefix(need.what, "the "), "a ") + "."}
		}
	}
	req.WeightGrams = GetSettingInt(tenantID, SettingDefaultParcelGrams)
	var lines []CourierShipmentLine
	if id := courierDataString(booking, "shipping_package_id"); id != "" {
		p, err := loadShippingPackage(schema, id)
		if err != nil {
			return req, nil, nil, err
		}
		if p.WeightKg > 0 {
			req.WeightGrams = int(math.Round(p.WeightKg * 1000))
		}
		req.LengthCM, req.WidthCM, req.HeightCM = p.LengthCm, p.WidthCm, p.HeightCm
		prices, err := orderLinePrices(schema, req.OrderID)
		if err != nil {
			return req, nil, nil, err
		}
		for _, it := range p.Items {
			lines = append(lines, CourierShipmentLine{SKU: it.SKU, Name: itemNameOr(tenantID, it.SKU), Qty: it.Qty, Price: prices[it.SKU]})
		}
	}
	collect, err := parcelCOD(schema, order, booking)
	if err != nil {
		return req, nil, nil, err
	}
	req.CODAmount = int(math.Round(collect))
	return req, order, lines, nil
}

func omsBillTotal(schema, billID string) (float64, error) {
	var total float64
	err := db.DB.QueryRow(fmt.Sprintf(
		`SELECT COALESCE(NULLIF(data->>'total_amount', '')::numeric, 0) FROM %s.documents WHERE doctype = 'OMSBill' AND id = $1`, schema), billID).Scan(&total)
	return total, err
}

func orderLinePrices(schema, orderID string) (map[string]float64, error) {
	out := map[string]float64{}
	rows, err := db.DB.Query(fmt.Sprintf(
		`SELECT COALESCE(data->>'sku', ''), COALESCE(NULLIF(data->>'unit_price', '')::numeric, 0)
		 FROM %s.documents WHERE doctype = 'SalesOrderLine' AND data->>'order_id' = $1 AND deleted_at IS NULL`, schema), orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sku string
		var price float64
		if err := rows.Scan(&sku, &price); err != nil {
			return nil, err
		}
		out[sku] = price
	}
	return out, rows.Err()
}

func itemNameOr(tenantID, sku string) string {
	if item, err := ResolveItemBySKU(tenantID, sku); err == nil {
		if name := strField(item.Data, "item_name"); name != "" {
			return name
		}
	}
	return sku
}

// CreateShipment makes the order on Shiprocket and returns its shipment id.
// The booking's own number is Shiprocket's order id, so the same booking never
// stands there under two numbers.
func (shiprocketAdapter) CreateShipment(ctx context.Context, cred map[string]string, req CourierShipmentRequest, order map[string]interface{}, lines []CourierShipmentLine) (string, error) {
	pickup := strings.TrimSpace(cred["pickup_location"])
	if pickup == "" {
		return "", fmt.Errorf("shiprocket credential missing pickup_location (the pickup address nickname in Shiprocket)")
	}
	token, err := shiprocketToken(ctx, cred)
	if err != nil {
		return "", err
	}
	items := make([]map[string]interface{}, 0, len(lines))
	sub := 0.0
	for _, l := range lines {
		items = append(items, map[string]interface{}{"name": l.Name, "sku": l.SKU, "units": l.Qty, "selling_price": l.Price})
		sub += l.Price * float64(l.Qty)
	}
	method := "Prepaid"
	if req.CODAmount > 0 {
		method, sub = "COD", float64(req.CODAmount)
	}
	size := func(v float64) float64 { // Shiprocket takes nothing under half a centimetre
		if v < 0.5 {
			return 10
		}
		return v
	}
	line2 := strField(order, "shipping_address_line2")
	line1 := strField(order, "shipping_address")
	if line1 == "" {
		line1 = req.RecipientAddress
	}
	payload := map[string]interface{}{
		"order_id": req.BookingID, "order_date": time.Now().In(BusinessLocation()).Format("2006-01-02 15:04"), "pickup_location": pickup,
		"billing_customer_name": req.RecipientName, "billing_last_name": "", "billing_address": line1, "billing_address_2": line2,
		"billing_city": strField(order, "shipping_city"), "billing_pincode": req.DestinationPincode, "billing_state": strField(order, "shipping_state"),
		"billing_country": "India", "billing_email": strField(order, "customer_email"), "billing_phone": req.RecipientPhone, "shipping_is_billing": true,
		"order_items": items, "payment_method": method, "sub_total": sub,
		"length": size(req.LengthCM), "breadth": size(req.WidthCM), "height": size(req.HeightCM), "weight": float64(req.WeightGrams) / 1000,
	}
	var response struct {
		ShipmentID json.Number `json:"shipment_id"`
		Message    string      `json:"message"`
	}
	if err := courierJSONCall(ctx, "shiprocket", http.MethodPost, strings.TrimRight(shiprocketBaseURL, "/")+"/orders/create/adhoc", shiprocketHeaders(token), payload, &response); err != nil {
		return "", err
	}
	if id := response.ShipmentID.String(); id != "" && id != "0" {
		return id, nil
	}
	return "", fmt.Errorf("shiprocket did not take the order: %s", response.Message)
}
