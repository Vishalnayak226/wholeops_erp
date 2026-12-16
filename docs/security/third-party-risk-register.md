---
doc_id: DOC-THIRDPARTY01
title: Third-party risk register
type: reference
status: draft
owner: security-owner
approvers: [documentation-maintainer, security-owner]
audience: [maintainers, security-owner]
applies_to: production as of 2026-12-16 (0.47.0); configuration-specific acceptance required
authority: proposed-policy
confidentiality: internal
last_verified: 2026-12-16
review_by: 2027-03-16
supersedes: none
superseded_by: none
---

# Third-party risk register

**Stage 49.16.6** — established 2026-09-16. Reuses
[threat-model.md](threat-model.md) §1.2's integration list as the source of
truth for *what* is integrated — this register adds the operational
dimensions §1.2 doesn't cover: data/access/criticality, contract/security
evidence, and the exit/credential-revocation/data-deletion plan for each.

**Reassess a row on material provider change or incident** — a provider
changing its own security posture, a breach disclosure, or this project
changing which capabilities it uses from that provider are all triggers,
not just the calendar `review_by` date above.

## How to read a row

- **Criticality** — what breaks if this provider is unavailable or
  compromised: **Critical** (the platform itself, or customer funds/data,
  directly at risk), **High** (a feature degrades or customer data is
  exposed but the platform keeps running), **Low** (cosmetic/non-data
  impact).
- **Data seen** — the most sensitive category of data this provider ever
  receives from this system, not the average case.
- **Evidence** — what this project has actually checked (a config file, a
  test, a code review), not a vendor's own marketing claim.

## Infrastructure

| Provider | Role | Criticality | Data seen | Contract/security evidence | Exit/revocation/deletion plan |
|---|---|---|---|---|---|
| DigitalOcean | Hosting (the single production droplet, `deploy/README.md`) | **Critical** | Everything — full database, application logs, backups at rest on the box | Standard DO terms; no dedicated enterprise security review performed | Data: encrypted backups already flow to the box owner independently of DO; destroying/recreating the droplet is the "exit" — `deploy/deploy.ps1` can redeploy to a fresh host from source + backup. Credential: root SSH key rotation is a manual operator action, not yet scripted — **tracked gap**. |
| Cloudflare (edge) | DNS, proxy, firewall and rate limit in front of every `wholeops.in` address since 2026-12-15 (`deploy/enable_tls.sh --cloudflare`, item 26.1.3b) | **Critical** (all traffic passes it) | Everything a browser and the server exchange: Cloudflare ends the visitor's TLS and opens its own to the server (Full (strict)) | `go run ./cmd/edgecheck` passes 29 of 29 against production; the server takes web traffic from Cloudflare's addresses only | Turn the proxy off in the dashboard and run `enable_tls.sh` without `--cloudflare`: Caddy gets its own certificates again. The setup token is deleted after use (owner checklist §7). |
| Cloudflare R2 (image drive) | Item photos of clients that save an image drive (`engines/image_drive.go`); app and minn use it | **High** (photos missing on screens and channels) | Product photos only | Keys are sealed with `CHANNEL_CREDENTIAL_KEY`; the drive is any S3-compatible store, saved per client | Save another drive and copy the photos (Settings › Integration), then delete the bucket and its token. |
| Railway | Test copy of the app (`railway.json`); no client uses it | **Low** | Test data only | Own database and keys; outside sending is off | Delete the project. |
| GitHub | Source hosting, CI/CD (`.github/workflows/ci.yml`), Actions runners | **Critical** (compromise = supply-chain compromise, per [threat-model.md](threat-model.md) persona P7) | Full source, CI secrets configuration (none of substance configured yet — see [secure-development-lifecycle.md](secure-development-lifecycle.md) §49.9.3) | Public repository; branch protection/CODEOWNERS enforcement is `[needs decision: org owner]`, tracked in that same document | Git history is fully portable (clone elsewhere); no proprietary lock-in. Revoking a compromised PAT/deploy key is a GitHub settings action. |
| Go module proxy (`proxy.golang.org`), `govulncheck` database | Build-time dependency resolution and vulnerability scanning | **Low** (build-time only, never reachable from the running production binary) | Nothing — public module names/versions only | `go.sum` pins every module's content hash; `internal/supplychain` tests enforce the ledger ([dependency-inventory.md](dependency-inventory.md)) | No exit needed — vendoring is a fallback already compatible with Go's toolchain if the proxy became untrusted. |

## Payments

| Provider | Role | Criticality | Data seen | Contract/security evidence | Exit/revocation/deletion plan |
|---|---|---|---|---|---|
| Razorpay | Payment links and their webhook (`engines/finance_payment_links.go`); test keys only, on app | **Critical** (money) once live keys are saved | Invoice number and amount, the payer's phone or email when a link is sent; never card data | Webhook signature is checked and a payment is booked once; no live payment yet (398.2) | Delete the keys on the client's Integrations page and the webhook at Razorpay. |
| Pine Labs | POS payment terminal integration | **Critical** (money) | Transaction amount/reference, terminal identifiers — **never full PAN/CVV/track data**, enforced by [verification-standards-matrix.md](verification-standards-matrix.md)'s data-protection row and confirmed by grep (49.6.2) | Terminal-mapping checks enforced in code (Stage 25.7); live settlement sandbox testing is a named open item (`26.2.5`, needs sandbox credentials) | Credential rotation/revocation is provider-side (terminal re-pairing); no PAN data is ever stored here to delete. |

## Messaging

| Provider | Role | Criticality | Data seen | Contract/security evidence | Exit/revocation/deletion plan |
|---|---|---|---|---|---|
| Operator-supplied SMTP (`SMTP_HOST` etc., `deploy/erp.env.example`) | Password reset, notifications | **High** (a compromised SMTP relay could intercept password-reset links) | Recipient email address + notification content (password-reset links are redacted from logs in production — `engines/telemetry_redaction.go`, Stage 49.6.7) | Operator brings their own provider; this project enforces no specific one, so evidence is whatever the deploying operator's SMTP provider offers | Changing SMTP provider is an env-var change; no data retained here beyond normal mail-send logs. |
| Telegram | Server alerts and release notices to the operator's phone (`OPS_ALERT_WEBHOOK_URL`, since 2026-12-13) | **Medium** (a missed alert) | Alert name, time and counts; no client records | Test alert delivered 2026-12-13 | Revoke the bot token and change one line in the server file. |
| WhatsApp (Meta), SMS (MSG91, Gupshup, Twilio) and the client's own mail server | Message senders a client may connect (`engines/crm_providers.go`); none connected on app or minn | **High** once used | Customer phone or email and the message text | Keys are sealed per client; a test send goes only to the test allowlist | Delete the sender in the client's settings; close the account with the provider. |
| CleverTap | Customer engagement/marketing messaging (per [threat-model.md](threat-model.md) §1.2) | **Medium** | Customer contact info for engagement campaigns, scoped to what the integration sends | Credential storage shares the same `CHANNEL_CREDENTIAL_KEY` encryption as channel connectors | Disconnecting the integration is a per-tenant credential removal; no separate data-deletion request has been exercised against CleverTap yet — **tracked as an open verification**. |

## Channel connectors (e-commerce)

| Provider | Role | Criticality | Data seen | Contract/security evidence | Exit/revocation/deletion plan |
|---|---|---|---|---|---|
| Shopify | Order/inventory sync; inbound webhooks | **High** | Order, customer and inventory data for the connected store | HMAC-verified inbound webhooks, fail-closed when `SHOPIFY_WEBHOOK_SECRET` is unset ([threat-model.md](threat-model.md) §1.2); credentials AES-256-GCM encrypted | Per-tenant credential deletion via `channel_credentials` row removal; Shopify-side app uninstall is the customer's own action. |
| BigCommerce, Magento, Unicommerce | Same connector pattern as Shopify | **High** | Same category as Shopify | Same encryption; keys are typed on the channel's own screen; no live store is connected yet (owner checklist §1) | Same per-tenant credential removal pattern. |

## Courier

| Provider | Role | Criticality | Data seen | Contract/security evidence | Exit/revocation/deletion plan |
|---|---|---|---|---|---|
| Delhivery, Shiprocket | AWB generation, pickup/cancel, NDR resolution, tracking | **Medium** | Customer shipping address, order reference | Webhook verification/manifest/RTO handling exists per the `courier-integrations.md` KB handbook (Stage 39.14); no live courier account is connected yet | Per-tenant credential removal; no persistent PII beyond what's needed for an active shipment. |

## AI

| Provider | Role | Criticality | Data seen | Contract/security evidence | Exit/revocation/deletion plan |
|---|---|---|---|---|---|
| OpenRouter, or another portal the client saves | Product photos made from an item's own photo, and cut-outs (`engines/pim_ai_photos.go`); on for app and minn | **Low** (drafts a person approves) | The product photo and a description of the item; no customer data | The key is sealed per client; nothing is published without approval | Delete the key on the Integrations page and at the provider. |

## Support and assessment providers

| Provider | Role | Criticality | Data seen | Contract/security evidence | Exit/revocation/deletion plan |
|---|---|---|---|---|---|
| *(none yet)* | Customer support tooling, external pentest/audit firm | n/a | n/a | **No formal support tooling or assessment provider engaged yet** — the external pentest referenced throughout this project's Stage 47/49 work (`20.5`/`26.11.1`) is a named open item, not yet contracted. Recorded honestly as an empty row rather than omitted, since 49.16.6 explicitly asks for support/assessment providers as a category. | n/a until one is engaged — when it is, this row gets real content, not a placeholder. |

---

Every row above traces back to something checked on the review date (a code
citation, a config file, the live clients' saved connections, or an open-item number) — no row
was filled from an assumption about what a typical ERP "probably" integrates
with.
