// engines: where each waiting item should go, and putting all of them away in one press.

package engines

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"wholeops_erp/db"
)

// Item 562.4: putting stock away was one item at a time, three presses each.
// The waiting list now carries the bin for every line, and one press puts them
// all where the list says. The move is the same one the single form makes
// (PutawayToBinForOwner), so capacity, hazmat, mix and owner rules all hold.

// PutawayLine is one waiting item with the bins it should go to.
type PutawayLine struct {
	PutawayWaiting
	Parts   []PutawayPart `json:"parts,omitempty"`
	BatchNo string        `json:"batch_no,omitempty"`
	Why     string        `json:"why"` // why these bins, or why none
	Warning string        `json:"warning,omitempty"`
}

// maxPutawayLines is how many waiting lines one look plans: each line asks
// for its own bins, and nobody carries more than this in one walk.
const maxPutawayLines = 200

// PlanPutaway gives each waiting line its bins.
func PlanPutaway(tenantID string, waiting []PutawayWaiting) ([]PutawayLine, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]PutawayLine, 0, len(waiting))
	for i, w := range waiting {
		line := PutawayLine{PutawayWaiting: w}
		if i >= maxPutawayLines {
			line.Why = "Put the lines above away first"
			out = append(out, line)
			continue
		}
		if err := planPutawayLine(tenantID, schema, &line); err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, nil
}

func planPutawayLine(tenantID, schema string, line *PutawayLine) error {
	qty := int(line.Waiting)
	if qty <= 0 {
		return nil
	}
	tracking, err := GetItemTracking(tenantID, line.Sku)
	if err != nil {
		return err
	}
	if tracking.TracksSerial() {
		line.Why = "Serial numbers: use RF Lot & Serial"
		return nil
	}
	if tracking.TracksBatch() {
		if line.BatchNo = receiptBatch(tenantID, line.GRN, line.Sku, qty); line.BatchNo == "" {
			line.Why = "More than one lot: use RF Lot & Serial"
			return nil
		}
	}
	plan, err := SuggestPutawayPlan(tenantID, line.Sku, line.Location, qty, line.BatchNo)
	if err != nil {
		return err
	}
	line.Parts, line.Why, line.Warning = plan.Parts, plan.Reason, plan.Warning
	if len(line.Parts) == 0 {
		bin, why, err := familiarBin(schema, line.Location, line.Sku, qty)
		if err != nil {
			return err
		}
		if bin != "" {
			line.Parts, line.Why = []PutawayPart{{bin, qty}}, why
			line.Warning = PutawayFillWarning(tenantID, line.Location, bin, line.Sku, qty)
		}
	}
	return nil
}

// familiarBin is the bin for a store with no putaway strategy: the one the
// item already sits in, else the store's only bin.
func familiarBin(schema, location, sku string, qty int) (bin, why string, err error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT b.data->>'bin_code', COALESCE(SUM(bs.qty), 0)
		  FROM %[1]s.documents b
		  LEFT JOIN %[1]s.bin_stock bs ON bs.bin_code = b.data->>'bin_code' AND bs.location_code = $1 AND bs.sku = $2 AND bs.condition = 'Good'
		 WHERE b.doctype = 'Bin' AND b.deleted_at IS NULL AND b.status = 'Active' AND b.data->>'location' = $1
		 GROUP BY 1 ORDER BY 2 DESC, 1`, schema), location, sku)
	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	type candidate struct {
		bin  string
		held int
	}
	var bins []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.bin, &c.held); err != nil {
			return "", "", err
		}
		bins = append(bins, c)
	}
	if err := rows.Err(); err != nil {
		return "", "", err
	}
	for _, c := range bins {
		if c.held <= 0 && len(bins) > 1 {
			break // not the item's bin, and there is a choice to make
		}
		if room, limited, _, _ := binRoom(schema, location, c.bin, sku); limited && room < qty {
			continue
		}
		if c.held > 0 {
			return c.bin, "This item is already there", nil
		}
		return c.bin, "The only bin", nil
	}
	return "", "", nil
}

// receiptBatch is the one lot the waiting quantity belongs to: the goods
// receipt brought this item in under a single batch, and all of it is still
// waiting. "" when it cannot be told.
func receiptBatch(tenantID, grnID, sku string, waiting int) string {
	if grnID == "" {
		return ""
	}
	grn, _, err := fetchDocData(tenantID, "GRN", grnID)
	if err != nil || grn == nil {
		return ""
	}
	batch, qty := "", 0.0
	for _, l := range jsonRows(grn["received_items"]) {
		if strField(l, "sku") != sku {
			continue
		}
		b := strField(l, "batch_no")
		if b == "" || (batch != "" && b != batch) {
			return ""
		}
		batch = b
		if v, ok := l["accepted_qty"]; ok {
			qty += numFromInterface(v)
		} else {
			qty += numFromInterface(l["qty"])
		}
	}
	if qty < float64(waiting) {
		return "" // part of what is waiting came in on an earlier receipt
	}
	return batch
}

// PutAllAway puts every line in the bins it was planned for. A line that is
// refused part-way keeps what did go in: the list read again shows the rest.
// startAt is the line a press that ran out of time goes on from, by its place.
func PutAllAway(ctx context.Context, tenantID string, lines []PutawayLine, startAt, userID string) (*BulkOutcome, error) {
	out := NewBulkOutcome()
	owners := map[string]string{}
	for taskAt := bulkFrom(len(lines), startAt, strconv.Itoa); taskAt < len(lines); taskAt++ {
		l := lines[taskAt]
		TaskProgress(taskAt, len(lines))
		if out.Stop(ctx, len(lines)-taskAt, strconv.Itoa(taskAt)) {
			break
		}
		what, item := firstNonEmpty(l.Name, l.Sku), BulkRef{"Item", l.Sku}
		if len(l.Parts) == 0 {
			out.Skip(what, firstNonEmpty(l.Why, "No bin"), item)
			continue
		}
		owner, read := owners[l.GRN]
		if !read && l.GRN != "" {
			owner = ReceiptOwner(tenantID, l.GRN)
			owners[l.GRN] = owner
		}
		out.did(what, item, putLineAway(tenantID, l, owner, userID))
	}
	return out, nil
}

func putLineAway(tenantID string, l PutawayLine, owner, userID string) error {
	for _, p := range l.Parts {
		bin := strings.TrimSpace(p.BinCode)
		if err := PutawayToBinForOwner(tenantID, l.Location, bin, l.Sku, p.Qty, owner, userID); err != nil {
			return err
		}
		if l.BatchNo == "" {
			continue
		}
		if err := RecordBatchPutaway(tenantID, bin, l.Sku, l.BatchNo, "Good", p.Qty, userID); err != nil {
			return fmt.Errorf("in bin %s, but its lot %s was not recorded: %w", bin, l.BatchNo, err)
		}
	}
	return nil
}

// RefillAllBins (item 562.5) makes every bin-to-bin move the replenishment
// list suggests for a location. Read inside the lock, so a second press finds
// the bins already full.
func RefillAllBins(ctx context.Context, tenantID, location, userID string) (*BulkOutcome, error) {
	out := &BulkOutcome{Skipped: []BulkSkip{}}
	err := OneAtATime(ctx, tenantID, "refill:"+location, func() error {
		out.Track()
		moves, err := GetBinReplenishmentSuggestions(tenantID, location)
		if err != nil {
			return err
		}
		for taskAt, m := range moves {
			TaskProgress(taskAt, len(moves))
			if out.Stop(ctx, len(moves)-taskAt, m.BinCode) {
				break
			}
			what, item := m.Sku+" to "+m.BinCode, BulkRef{"Item", m.Sku}
			if m.FromBinCode == "" || m.MoveQty <= 0 {
				out.Skip(what, "No reserve stock", item)
				continue
			}
			out.did(what, item, ExecuteBinReplenishment(tenantID, m.FromBinCode, m.BinCode, m.Sku, m.MoveQty, userID))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
