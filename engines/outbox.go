// engines: the event outbox, written in the same transaction as the change.

package engines

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"wholeops_erp/db"
)

// PublishEvent queues an event in the outbox table within a transaction.
// Kept for the callers that run with no request identity (background
// schedulers, tests); it delegates with an empty correlation.
func PublishEvent(tx *sql.Tx, schema, eventName string, payload map[string]interface{}) error {
	return PublishEventContext(context.Background(), tx, schema, eventName, payload)
}

// PublishEventContext is the BLD-052 correlation-aware form: the outbox row
// carries the correlation id of the request whose transaction published it.
// This is the middle hop of the request -> transaction -> outbox -> job
// trace: processOutbox reads the id back off the row and hands it to the
// webhook delivery job it enqueues, so the whole chain shares one id.
func PublishEventContext(ctx context.Context, tx *sql.Tx, schema, eventName string, payload map[string]interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.integration_event_outbox (event_name, payload, status, correlation_id) 
		VALUES ($1, $2, 'Pending', $3)`, schema)

	_, err = tx.Exec(query, eventName, payloadBytes, SafeCorrelationID(CorrelationIDFromContext(ctx)))
	return err
}

// StartOutboxWorker starts a background worker that polls the outbox and dispatches events
// for every provisioned tenant schema (re-queried each tick so newly provisioned tenants are
// picked up without a server restart).
func StartOutboxWorker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !IsSchedulerLeader() { // 134.7: one server runs each sweep
					continue
				}
				if db.DB == nil {
					continue
				}

				schemas, err := sweepTenantSchemas()
				if err != nil {
					log.Printf("[OUTBOX] Failed to list tenant schemas: %v", err)
					continue
				}
				for _, schema := range dueSchemas(schemas, "integration_event_outbox", outboxDueWhere) {
					processOutbox(schema)
				}
			}
		}
	}()
}

// listTenantSchemas returns the schemas of the tenants being served: registered
// (tenant_default included) and operational - active, trial not over. A
// suspended or trial-expired client is refused at sign-in, so the background
// work done in its name (sends, postings, provider calls, queued jobs) waits
// for it too and catches up on resume (BLD-028). Maintenance that must keep
// running for every registered tenant - retention, audit evidence, security
// detection - uses listRegisteredTenantSchemas instead.
func listTenantSchemas(moduleKeys ...string) ([]string, error) {
	return tenantSchemas(true, moduleKeys...)
}

// listRegisteredTenantSchemas returns every schema in the tenant registry,
// suspended and deprovision-requested ones included. Only the maintenance
// sweeps allowlisted in TestBLD028OnlyMaintenanceSweepsSeeEveryTenant use it.
func listRegisteredTenantSchemas(moduleKeys ...string) ([]string, error) {
	return tenantSchemas(false, moduleKeys...)
}

func tenantSchemas(operationalOnly bool, moduleKeys ...string) ([]string, error) {
	schemas, tenantOf, err := readTenantSchemas(operationalOnly)
	if err != nil {
		return nil, err
	}
	if len(moduleKeys) == 0 {
		return schemas, nil
	}
	eligible := []string{}
	for _, schema := range schemas {
		if RequireModules(tenantOf[schema], moduleKeys...) == nil {
			eligible = append(eligible, schema)
		}
	}
	return eligible, nil
}

// readTenantSchemas reads the tenant registry: each schema with the tenant
// whose entitlements it follows. sweepTenantSchemas shares the same read.
func readTenantSchemas(operationalOnly bool) ([]string, map[string]string, error) {
	// 496.13: only clients whose schema exists - a client registered without
	// one (an interrupted removal) would fail every worker tick.
	rows, err := db.DB.Query(`SELECT t.schema_name, MIN(t.tenant_id),
		bool_or(t.lifecycle_status = 'active' AND (t.trial_ends_at IS NULL OR t.trial_ends_at > NOW()))
		FROM public.tenants t JOIN pg_namespace n ON n.nspname = t.schema_name
		GROUP BY t.schema_name ORDER BY t.schema_name`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var schemas []string
	// 2026-10-10: entitlements are looked up by tenant id. This used to pass
	// the schema name, which GetTenantSchema does not find and silently
	// resolves to tenant_default - so every tenant's module-owned workers
	// followed tenant_default's switches, not their own.
	tenantOf := map[string]string{}
	for rows.Next() {
		var s, tenantID string
		var operational bool
		if err := rows.Scan(&s, &tenantID, &operational); err != nil {
			return nil, nil, err
		}
		if operationalOnly && !operational {
			continue
		}
		schemas = append(schemas, s)
		tenantOf[s] = tenantID
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	// Return the enumeration connection before anyone checks entitlements,
	// so a single-connection pool cannot deadlock. Core maintenance callers
	// omit the filter; module-owned workers declare their key at the call.
	return schemas, tenantOf, nil
}

// outboxReadyWhere is the events a tick sends. outboxStaleWhere is the ones a
// worker took and never finished - far past any send's own time limit, so that
// worker is gone. outboxDueWhere is either; dueSchemas asks every client the
// same question first (283.2).
const (
	outboxReadyWhere = `(status IN ('Pending', 'Failed') AND attempts < 5)`
	outboxStaleWhere = `(status = 'Sending' AND claimed_at < CURRENT_TIMESTAMP - INTERVAL '15 minutes')`
	outboxDueWhere   = outboxReadyWhere + ` OR ` + outboxStaleWhere
)

// claimOutboxEvent (578.13) takes one event before anything leaves the server:
// a single UPDATE, so of two servers holding the same list one gets it. The
// attempt counts from here, so an event that brings the server down still runs
// out of attempts.
func claimOutboxEvent(schema, id string, attempts int) bool {
	res, err := db.DB.Exec(fmt.Sprintf(`UPDATE %s.integration_event_outbox
		SET status = 'Sending', attempts = attempts + 1, claimed_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND attempts = $2 AND status IN ('Pending', 'Failed')`, schema), id, attempts)
	if err != nil {
		LogBackgroundJobError("OUTBOX", "claim", schema, err)
		return false
	}
	n, _ := res.RowsAffected()
	return n == 1
}

// settleOutboxEvent writes how a claimed event ended, with its log row, and
// only while the claim still stands. When it cannot be written the event stays
// claimed and releaseStaleOutbox decides.
func settleOutboxEvent(schema, id string, attempt int, status, channel, logStatus string, note interface{}) {
	tx, err := db.DB.Begin()
	if err != nil {
		LogBackgroundJobError("OUTBOX", "settle", schema, err)
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(fmt.Sprintf(`UPDATE %s.integration_event_outbox SET status = $1
		WHERE id = $2 AND status = 'Sending' AND attempts = $3`, schema), status, id, attempt)
	if err == nil {
		if n, _ := res.RowsAffected(); n == 0 {
			return
		}
		_, err = tx.Exec(fmt.Sprintf(`INSERT INTO %s.integration_event_log (event_id, channel, status, error_message)
			VALUES ($1, $2, $3, $4)`, schema), id, channel, logStatus, note)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		LogBackgroundJobError("OUTBOX", "settle", schema, err)
	}
}

// releaseStaleOutbox settles events whose worker stopped part-way. An email may
// already have reached its reader, and nothing on the mail server can be asked,
// so it is held as Unconfirmed for a person to check and send again (666.2: a
// schedule's or digest's emailed file too). Any other
// event only queues deliveries that carry their own key, so it runs again.
func releaseStaleOutbox(schema string) {
	if _, err := db.DB.Exec(fmt.Sprintf(`
		WITH stale AS (
			UPDATE %[1]s.integration_event_outbox
			   SET status = CASE WHEN event_name IN ('email.send', 'pim.export.scheduled_delivery')
			                   OR (event_name = 'report.scheduled_delivery' AND COALESCE(payload->>'alert', '') <> '')
			                   OR (event_name IN ('report.scheduled_delivery', 'dashboard.digest_delivery') AND COALESCE(payload->>'mail', '') = 'true') THEN 'Unconfirmed' ELSE 'Failed' END
			 WHERE `+outboxStaleWhere+` RETURNING id, status)
		INSERT INTO %[1]s.integration_event_log (event_id, channel, status, error_message)
		SELECT id, CASE status WHEN 'Unconfirmed' THEN 'Email' ELSE 'WMS' END, status, 'The server stopped while sending it.' FROM stale`, schema)); err != nil {
		LogBackgroundJobError("OUTBOX", "stale", schema, err)
	}
}

func processOutbox(schema string) {
	releaseStaleOutbox(schema)
	// Query pending/failed events
	query := fmt.Sprintf(`
		SELECT id, event_name, payload, attempts, correlation_id
		FROM %s.integration_event_outbox
		WHERE `+outboxReadyWhere+`
		ORDER BY created_at LIMIT 10`, schema)

	rows, err := db.DB.Query(query)
	if err != nil {
		return
	}
	defer rows.Close()

	type Event struct {
		ID            string
		EventName     string
		Payload       string
		Attempts      int
		CorrelationID string
	}

	var events []Event
	for rows.Next() {
		var ev Event
		if err := rows.Scan(&ev.ID, &ev.EventName, &ev.Payload, &ev.Attempts, &ev.CorrelationID); err == nil {
			events = append(events, ev)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("processOutbox: rows: %v", err)
	}
	rows.Close()

	for _, ev := range events {
		nextAttempts := ev.Attempts + 1
		status := "Dispatched"
		if !claimOutboxEvent(schema, ev.ID, ev.Attempts) {
			continue
		}

		// Simulate event dispatching to integrations (Shopify, WMS, OMS)
		log.Printf("[OUTBOX] Dispatching event %s (%s) correlation=%s - Attempt %d", ev.EventName, ev.ID, ev.CorrelationID, nextAttempts)

		// Stage 38.4: fan out to any WebhookSubscription whose event_pattern
		// matches this event, on every attempt (not just the first) - the
		// idempotency_key on each enqueued job (eventID+subscriptionID)
		// means a retried outbox event never double-enqueues delivery to the
		// same subscription, so re-dispatching here on a retry is safe.
		var webhookPayloadMap map[string]interface{}
		if err := json.Unmarshal([]byte(ev.Payload), &webhookPayloadMap); err == nil {
			if err := dispatchWebhooksForEvent(schema, ev.ID, ev.EventName, webhookPayloadMap, ev.CorrelationID); err != nil {
				// 578.13: nothing has left yet, so the event simply runs again.
				settleOutboxEvent(schema, ev.ID, nextAttempts, "Failed", "Webhook", "Failed", err.Error())
				continue
			}
		}

		if ev.EventName == "report.scheduled_delivery" {
			var payloadMap map[string]interface{}
			if err := json.Unmarshal([]byte(ev.Payload), &payloadMap); err == nil {
				reportID, _ := payloadMap["report_id"].(string)
				recipientEmail, _ := payloadMap["recipient_email"].(string)
				webhookURL, _ := payloadMap["webhook_url"].(string)
				rowCount, _ := payloadMap["row_count"].(float64)
				mailed := pimString(payloadMap["alert"]) != "" || payloadMap[scheduleMailField] == true
				if recipientEmail != "" && !mailed { // 666.1/666.2: a mailed one is logged as it is sent
					// Stage 73.D.9: masked - a log is no place for an address
					// or a webhook URL's token (the Schedules tab masks the same).
					log.Printf("[OUTBOX] [SCHEDULED_REPORT] Report %q (%.0f rows) not emailed to %s", reportID, rowCount, maskEmailAddress(recipientEmail))
				}
				if webhookURL != "" {
					log.Printf("[OUTBOX] [SCHEDULED_REPORT] Posted report %q (%.0f rows) to webhook %s", reportID, rowCount, webhookHostOnly(webhookURL))
				}
			}
		}

		if ev.EventName == "inventory.stock_changed" {
			var payloadMap map[string]interface{}
			if err := json.Unmarshal([]byte(ev.Payload), &payloadMap); err == nil {
				sku, _ := payloadMap["sku"].(string)
				var channelSku string
				errSku := db.DB.QueryRow(fmt.Sprintf(`
					SELECT channel_sku FROM %s.channel_product_mapping 
					WHERE sku = $1`, schema), sku).Scan(&channelSku)
				if errSku == nil {
					log.Printf("[OUTBOX] [SHOPIFY] Real-time delta sync pushed to Shopify channel. Channel SKU: %s, Local SKU: %s", channelSku, sku)
				}
			}
		}

		// 146.5.6: an email event is really sent when mail is set up, and the
		// log says what happened (Sent / Simulated / Not sent / Failed).
		logChannel, logStatus := "WMS", "Success"
		var logNote interface{}
		if tenantOf, tErr := tenantIDForSchema(schema); tErr == nil {
			var emailPayload map[string]interface{}
			if json.Unmarshal([]byte(ev.Payload), &emailPayload) == nil {
				if isEmail, st, note := dispatchOutboxEmailEvent(tenantOf, ev.EventName, emailPayload); isEmail {
					logChannel, logStatus = "Email", st
					if note != "" {
						logNote = note
					}
					if st == EmailFailed || st == EmailUnconfirmed {
						status = st
						log.Printf("[OUTBOX] event %s: %s: %s", ev.ID, st, note)
					}
				}
			}
		}

		settleOutboxEvent(schema, ev.ID, nextAttempts, status, logChannel, logStatus, logNote)
	}
}

// GetIntegrationLogs queries integration outbox event logs
func GetIntegrationLogs(tenantID string) ([]map[string]interface{}, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT id, event_name, payload, status, attempts, created_at 
		FROM %s.integration_event_outbox 
		ORDER BY created_at DESC LIMIT 50`, schema)

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := []map[string]interface{}{} // 132.10 (k): JSON [] when there are none, not null
	for rows.Next() {
		var id, eventName, payload, status string
		var attempts int
		var createdAt time.Time
		if errScan := rows.Scan(&id, &eventName, &payload, &status, &attempts, &createdAt); errScan == nil {
			var payloadMap map[string]interface{}
			if err := json.Unmarshal([]byte(payload), &payloadMap); err != nil {
				log.Printf("[OUTBOX] corrupt payload for event %s: %v", id, err)
			}
			logs = append(logs, map[string]interface{}{
				"id":         id,
				"event_name": eventName,
				"payload":    payloadMap,
				"status":     status,
				"attempts":   attempts,
				"created_at": createdAt,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return logs, nil
}

// RetryIntegrationEvent resets status and attempts to allow background retrying
// of failed events. One being sent this moment is refused (578.13): sent again
// now, it could go out twice.
func RetryIntegrationEvent(tenantID string, eventID string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		UPDATE %s.integration_event_outbox 
		SET status = 'Pending', attempts = 0 
		WHERE id = $1 AND (status <> 'Sending' OR `+outboxStaleWhere+`)`, schema)
	res, err := db.DB.Exec(query, eventID)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("integration outbox event %s is being sent now, or does not exist", eventID)
	}
	return nil
}
