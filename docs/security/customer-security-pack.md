---
doc_id: DOC-CUSTSECPACK01
title: Customer security pack
type: reference
status: draft
owner: security-owner
approvers: [documentation-maintainer, security-owner]
audience: [customers, prospective customers, security-owner]
applies_to: production as of 2026-12-16 (0.47.0); configuration-specific acceptance required
authority: proposed-policy
confidentiality: customer
last_verified: 2026-12-16
review_by: 2027-03-16
supersedes: none
superseded_by: none
---

# Customer security pack

**Stage 49.16.3** — established 2026-09-16. The one document meant to leave
this repository and go to a customer, prospect, or their security reviewer
during due diligence. Everything in it is true and current as of the review
date above; everything it omits (specific unresolved findings, exact patch
timing, exploit-enabling detail) is omitted on purpose, per
[vulnerability-disclosure-lifecycle.md](vulnerability-disclosure-lifecycle.md)'s
confidentiality section — a reviewer who needs that level of detail gets it
under NDA, not in a document meant for general distribution.

> **What this is not.** Not a certification, not an audit opinion, not a claim
> of ISO/SOC attestation (none exists — see §7). It is an honest architecture
> and control summary, written the same way every other document in
> `docs/security/` is: every claim points at something real in this
> repository, and every open gap is named as a gap, not hidden.

## 1. Architecture and data flow

Single-tenant-per-schema multi-tenant ERP: one Go binary (`erp-server`), one
PostgreSQL database, one **schema per tenant** (`tenant_<name>`), with a
shared `public.tenants` registry mapping tenants to their schema. A request
resolves its tenant first (subdomain or explicit header, depending on
deployment mode — see §2), then every subsequent query is scoped to that
tenant's schema by the application layer, not by a shared table with a
`tenant_id` column a query could forget to filter on. Full trust-boundary
detail (numbered, for anyone doing a deeper review) is in
[threat-model.md](threat-model.md) §3.

**A customer's reviewer can read the source.** Every control described in this
pack, including the ones that are incomplete, can be checked in the code itself
on request. This pack does not describe *specific unpatched weaknesses*: those
would be a roadmap for an attacker.

## 2. Deployment and shared-responsibility model

The only configuration with production evidence today is a **single
self-hosted box** behind Cloudflare: one droplet, systemd-managed application,
PostgreSQL on the same host over loopback, Caddy in front of it
([threat-model.md](threat-model.md) §1.1, configuration D2). Each client has
its own address, and a session works only on the address of its own client.
The server accepts web traffic from Cloudflare alone.

| Responsibility | Who owns it |
|---|---|
| Application code, its own vulnerabilities and their fixes | This project (see §5, §6) |
| TLS certificates | Cloudflare for visitors; a Cloudflare origin certificate between Cloudflare and the server |
| Physical/network security of the host | Whoever hosts the deployment (today: a single DigitalOcean droplet — see the third-party inventory, §8) |
| Tenant configuration choices (roles granted, MFA enforcement, retention settings) | The tenant administrator |
| Data the tenant chooses to import, and its accuracy | The tenant |

## 3. Encryption, keys, backup and disaster recovery

**Encryption.** TLS in transit, to Cloudflare and again from Cloudflare to the
server. At rest: connector credentials
(Shopify/BigCommerce/Magento tokens) and nightly backups are AES-256-GCM/
AES-256 encrypted; passwords are bcrypt-hashed, never stored plain. Full key
inventory — what each key protects and how it rotates — is public in
[README.md](README.md)'s "Data classification, keys and secrets" table,
because a customer's security reviewer asking "what happens if a key leaks"
deserves a real answer, not "trust us."

**Backup and DR**, honestly, gaps included: nightly encrypted `pg_dump`,
14-day on-box retention (`docs/operations/backup-restore.md`), a documented
and scriptable monthly restore-drill procedure. A missed or failed backup
alerts the operator's phone (live since 2026-12-13). **One known gap, not
hidden:** there is no off-box backup copy today, so losing the host loses the
backups with it. The copy to separate storage and recovery to any minute are
built and drilled, and not yet switched on in production. A customer whose contract requires an RPO/RTO commitment beyond
what a 14-day on-box daily backup provides should raise that explicitly
before relying on this deployment as-is.

## 4. Access control and separation of duties

Role-based access (built-in Super Admin/Store Manager/Cashier roles plus
custom table-driven roles), field-level permission enforcement, and a
maker-checker approval engine for controlled actions (discounts over
threshold, refunds, master-data changes) — an initiator cannot approve their
own controlled action by default. Every authenticated route is classified and
tested against exactly this ([verification-standards-matrix.md](verification-standards-matrix.md)
ASVS V4/V8 rows). Two-step login is enforced by role on every production
client since 2026-12-13.

**Support access.** The operator can open a client's account from the platform's
Control Panel, under the operator's own password and two-step login. It uses a
support user nobody can sign in as with a password, and a single-use code that
expires in a minute. Every opening is written to that client's own audit log with
the operator's name. It does not wait for the client's consent; a client that
needs that should ask for it in the contract.

## 5. Logging, incident response and vulnerability process

**Audit trail.** Every business-critical action is recorded with independently
signed evidence (per-row HMAC) plus periodic checkpoints that detect
*deletion*, not just tampering of what remains — a chain-hash design was
deliberately rejected because it does not survive concurrent writes at this
system's actual throughput. See [README.md](README.md)'s test table for the
specific regression tests this claim rests on.

**Incident response.** A documented containment/eradication/recovery process
exists; see [vulnerability-disclosure-lifecycle.md](vulnerability-disclosure-lifecycle.md)
§49.15.6 for the honest status of live-drilling it (documented, not yet
timed end-to-end).

**Vulnerability handling.** Public reporting channel, safe-harbor terms and
severity-based remediation SLOs are all in
[SECURITY.md](../../SECURITY.md) and its companion lifecycle document —
this is the same document a reporter or a customer's security team would be
pointed at.

## 6. Subprocessors, residency and retention

Every outbound third party this system talks to on a customer's behalf —
channel connectors, couriers, payment terminal, hosting — is inventoried in
[third-party-risk-register.md](third-party-risk-register.md), including which
ones see customer data, at what criticality, and what the exit/deletion plan
is if a subprocessor relationship ends. Data residency and statutory
retention are the explicit subject of Stage 47.16/48.6, tracked as an open,
counsel-reviewed program, not asserted here.

## 7. Independent assessment

**None has been performed yet.** No ISO/SOC/industry attestation exists, and
no third-party penetration test has been engaged (tracked as an open item,
`20.5`/`26.11.1` in this project's own backlog). This section will be updated
the day either changes — a customer relying on this pack today is relying on
this project's own internal testing (unit/integration/adversarial test
suites already in the codebase) and on its own reading of the source (§1),
not on an external attestation.

## 8. Third-party inventory

See [third-party-risk-register.md](third-party-risk-register.md) for the full
list (hosting, DNS/TLS, payment, messaging, courier/channel connectors,
code/CI dependencies) with criticality and evidence status for each.

## 9. Supported versions and residual/configuration risk

**Supported versions:** only the latest numbered release receives security
fixes - the current number, supported configuration, open risks and dated
assurance scope are in the generated
[security assurance statement](../qa/generated/security-assurance-statement.md),
which is the current answer whenever this pack and it disagree. **Residual/configuration risks a customer should be
aware of before go-live**, named rather than buried: no off-box backup copy
exists today (§3); one server runs everything, with no standby; no independent
assessment has been performed yet (§7). Each is a tracked item in this
project's own backlog. Closed since September: two-step login is enforced by
role, scripts and styles run from our own address only, and a write from
another site is refused.

---

**Requesting more detail?** A customer under NDA can be given deeper evidence
(specific test names, `risk-register.md` rows, `attack_surface.json`) than
what's appropriate for general distribution in this pack — ask through the
channel in [SECURITY.md](../../SECURITY.md).
