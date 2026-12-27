---
doc_id: OPS-INSTALL-001
title: Install from zero, and the sandbox rehearsal
type: procedure
status: draft
owner: operations-owner
approvers: [operations-owner, engineering-owner]
audience: [operators, maintainers]
applies_to: new host install check and sandbox rehearsal; scoped release acceptance required
authority: source
confidentiality: internal
last_verified: 2026-12-15
review_by: 2027-02-10
supersedes: none
superseded_by: none
verification_scope: installcheck and the sandbox built and tested on a scratch database on 2026-11-10 (erp-5c); Part 1 steps 8-17 (Cloudflare) run on app.wholeops.in on 2026-12-15 (ask 546); the other steps are as that server has them, not yet run end to end on a new host
---

# Install from zero, and the sandbox rehearsal

Stage 47.12.6 (sandbox) and 47.12.8 (install check). Operator steps, in order.

## Part 1 - Set up a new server

Every step a new server needs, in day-1 order. It is what app.wholeops.in was given; the table at the end of this part says which steps it has. Background for each step is in [deploy/README.md](../../deploy/README.md). `<domain>` is the client's domain (`wholeops.in` here) and `<server>` the server's public address.

**A new client on a server that is already running needs only step 22.** Its address, `<slug>.<domain>`, is covered by the wildcard DNS record and by both certificates, so nothing changes at Cloudflare or on the server.

### The server

1. **Create it.** Ubuntu 22.04 LTS or newer, 64-bit, at least 10 GB of disk. Use at least 1 GB of memory: app.wholeops.in runs on 1 GB with a 512 MB swap file, moved up from 512 MB on 2026-12-27 because it was short of memory. Add your SSH key when you create it, so password login stays off.
2. **Harden it and keep it light** (as root):

   ```bash
   adduser --system --group --home /opt/erp --shell /usr/sbin/nologin erp
   ufw allow OpenSSH && ufw allow 80,443/tcp && ufw --force enable   # step 16 narrows 80,443 to Cloudflare
   apt update && apt upgrade -y
   apt purge -y snapd                                                   # unused; frees disk and memory
   mkdir -p /etc/systemd/journald.conf.d
   printf '[Journal]\nSystemMaxUse=100M\n' > /etc/systemd/journald.conf.d/erp-size.conf
   systemctl restart systemd-journald
   ```

   - `sshd -T | grep passwordauthentication` must read `no`.
   - Ubuntu installs security updates by itself (`unattended-upgrades`). Leave it on.
   - With 1 GB of memory or less, add a 512 MB swap file: `fallocate -l 512M /swapfile && chmod 600 /swapfile && mkswap /swapfile && swapon /swapfile`, plus its line in `/etc/fstab`.
3. **PostgreSQL:** install it, create the `erp` role and the `wholeops_erp` database, and check the log settings ([deploy/README.md A2](../../deploy/README.md#a2-install-postgresql-create-the-database--role)). Optional, in a quiet hour: split the roles with `deploy/postgres_harden.sql` (A2.5).
4. **Caddy:** install it from its own package source (A3).
5. **App folder and env file.** Copy the repository's `deploy/` folder to `/opt/erp/deploy`, then create the env file and its secrets:

   ```
   installcheck -env /etc/erp/erp.env -init-secrets -backup-dir /opt/erp/backups -channel stable
   ```

   - The file is created with mode 600 and filled with random `JWT_SECRET`, `BACKUP_ENCRYPTION_KEY`, `CHANNEL_CREDENTIAL_KEY`, `STORED_VALUE_KEY` and `AUDIT_SIGNING_KEY`. A value that is already set is **never** replaced, on this run or any later one. A `CHANGE_ME` placeholder counts as not set.
   - Add `DATABASE_URL` yourself (copy the line from `deploy/erp.env.example`). The tool does not invent a database password.
   - Add the lines for this server:

     ```
     HOST=127.0.0.1
     PORT=8080
     TRUST_PROXY=1
     CORS_ALLOWED_ORIGINS=https://app.<domain>
     TENANT_BASE_DOMAIN=<domain>
     ERP_PLATFORM_OPERATORS=default:admin
     ```

     `ERP_PLATFORM_OPERATORS` names who may use the Data Console (Admin Guide C.7).
   - **Back the file up now** (a password manager, not the server). A lost backup key means the backups cannot be opened.
6. **Service unit:** `sudo bash /opt/erp/deploy/install_service_unit.sh`. It installs the locked-down `erp.service` and puts the old one back if the new one fails. Every deploy runs it again.
7. **First deploy:** `.\deploy\deploy.ps1 -Target root@<server>` from the laptop ([deploy/README.md Part B](../../deploy/README.md#part-b--first-deploy-from-your-windows-dev-machine)). The server checks the release signature before the new binary runs; the first signed deploy pins the key it brings. The Release and Deploy clicks serve the server named in `release/config.json` (`target`, `hosts`). Check on the server: `curl -s localhost:8080/api/v1/version`. To check a binary by hand before it runs: `installcheck -env /etc/erp/erp.env -release-bin ./erp-server -release-sig ./erp-server.sig -pub release/signing.pub`; a file that was changed, or built anywhere else, fails.

### Domain and Cloudflare in front (26.1.3b)

The domain's DNS is on Cloudflare (free plan). Cloudflare then stands in front of the server: its managed firewall rules, DDoS absorption and a sign-in flood rule. The server takes web traffic from Cloudflare only.

8. **Domain on Cloudflare:** add the domain to Cloudflare and set its nameservers at the registrar.
9. **DNS records** (Cloudflare › DNS), both `A` to `<server>` and **grey cloud (DNS only)** for now:
   - `app`, for the platform;
   - `*`, for every client address (`minn.<domain>`).
10. **A token for this zone only** (My Profile › API Tokens › Create Token › Custom token):
    - Permissions: Zone · Zone · Read; Zone · DNS · Edit; Zone · Zone Settings · Edit; Zone · Zone WAF · Edit; Zone · SSL and Certificates · Edit.
    - Zone Resources: Include · Specific zone · `<domain>`. A short expiry is fine.
    - Save it in a file on the laptop, never in chat or the repository. Delete it when step 17 passes.
11. **Origin certificate.** The key is made on the server and never leaves it:

    ```bash
    umask 077
    openssl ecparam -name prime256v1 -genkey -noout -out /etc/caddy/origin.key
    openssl req -new -key /etc/caddy/origin.key -subj "/CN=<domain>" \
      -addext "subjectAltName=DNS:<domain>,DNS:*.<domain>" -out /root/origin.csr
    chown root:caddy /etc/caddy/origin.key && chmod 0640 /etc/caddy/origin.key
    ```

    - Cloudflare signs `/root/origin.csr`: SSL/TLS › Origin Server › Create Certificate › *Use my private key and CSR*, hostnames `<domain>` and `*.<domain>`, 15 years. (Or the API: `POST /certificates` with `request_type` `origin-ecc`.)
    - Save the certificate as `/etc/caddy/origin.pem` (`chown root:caddy`, `chmod 0644`) and delete the CSR.
    - Check that the certificate matches the key:

      ```bash
      [ "$(openssl x509 -in /etc/caddy/origin.pem -noout -pubkey | sha256sum)" = \
        "$(openssl pkey -in /etc/caddy/origin.key -pubout | sha256sum)" ] && echo MATCH
      ```
12. **Zone settings.** Set these before the cloud turns orange; they act only on traffic through Cloudflare.

    | Where | Setting | Value | Why |
    |---|---|---|---|
    | Caching › Configuration | Browser Cache TTL | Respect existing headers | The app sends `no-cache`, so a release reaches every browser at once |
    | Scrape Shield | Email Address Obfuscation | Off | It rewrites the app's pages |
    | SSL/TLS › Edge Certificates | Minimum TLS Version | TLS 1.2 | |
    | SSL/TLS › Edge Certificates | Always Use HTTPS | Off | Caddy already moves http to https |
    | Security › Settings | Security Level | Essentially off | A challenge page breaks the app's own calls, webhooks and tills |
    | Security › Bots | Bot Fight Mode | Off | The free plan cannot exempt webhooks (Razorpay, Shopify, couriers) or API clients |

    - The Cloudflare Free Managed Ruleset and the DDoS rules are on by default. Nothing to do.
    - **One rate limiting rule** (Security › WAF › Rate limiting rules; the free plan allows one). Name: *Sign-in flood guard*. When the URI Path is in `/api/v1/login`, `/api/v1/auth/mfa/verify`, `/api/v1/auth/mfa/activate`, `/api/v1/auth/forgot-password`, `/api/v1/auth/reset-password`, `/api/v1/auth/operator-handoff` or `/api/v1/store-app/pin/login`: same IP, 20 requests per 10 seconds, then Block for 10 seconds. The app's own limit is 5 a minute per address, so real users never reach this one.
13. **Orange cloud on** for `app` and `*`. Then **wait 5 minutes.** Until DNS caches expire, some visitors still reach the server directly, and step 14 would hand them a certificate only Cloudflare trusts.
14. **Server side**, as root:

    ```bash
    sudo bash /opt/erp/deploy/enable_tls.sh app.<domain> <acme-email> --cloudflare \
      --origin-cert /etc/caddy/origin.pem --origin-key /etc/caddy/origin.key
    ```

    - It refuses to run until `app.<domain>` resolves to Cloudflare.
    - It writes Cloudflare's current address ranges into Caddy (`trusted_proxies`) and into the app (`TRUSTED_PROXY_CIDRS`), so each visitor keeps their own sign-in limit.
    - It switches Caddy to the origin certificate and restarts the app. Later restarts and deploys make pages wait a second or two instead of failing: Caddy holds each request for up to 20 seconds.
15. **SSL/TLS mode: Full (strict)** (SSL/TLS › Overview).
16. **Lock the web ports to Cloudflare** (SSH stays open), as root:

    ```bash
    for c in $(curl -fsS https://www.cloudflare.com/ips-v4; echo; curl -fsS https://www.cloudflare.com/ips-v6); do
      ufw allow proto tcp from "$c" to any port 80,443 comment cloudflare
    done
    ufw delete allow 80,443/tcp
    ```

    - Do steps 13-16 in a quiet hour. A browser that was already open before step 13 can keep the server's old address, and once the lock is on it shows the ERP as down. Closing the whole browser and opening it again fixes it (seen 2026-12-15). Tell anyone using the app to do that.
    - No DigitalOcean cloud firewall is needed for this: ufw's default is deny, and step 17 proves the lock from outside.
    - Cloudflare seldom changes [its list](https://www.cloudflare.com/ips/). The daily cleanup (step 20) compares it with this server and alerts when they differ; it changes nothing. On that alert, run step 14 and the `for` loop above again, or visitors through a new range are refused. For a range Cloudflare dropped, also run `ufw delete allow proto tcp from <range> to any port 80,443`.
17. **Check from outside** (the laptop, not the server):

    ```
    go run ./cmd/edgecheck -base https://app.<domain> -direct-host <server> -tenant-base-domain <domain>
    ```

    - Every row must pass. `edge-posture` reads *behind Cloudflare*, and `origin-locked-to-cloudflare:80` and `:443` prove the server's own address no longer answers.
    - Open `https://app.<domain>` and one client address, and sign in.
    - In `/var/log/caddy/erp-access.log` on the server, `client_ip` must be your own address, not Cloudflare's.
    - `installcheck -domain app.<domain> -public-ip <server> ...` (step 5's other flags) as root. Behind Cloudflare the domain resolves to Cloudflare, hence `-public-ip`.

**Without Cloudflare** (a domain whose DNS is elsewhere): do step 9 only, then run `sudo bash /opt/erp/deploy/enable_tls.sh app.<domain> <acme-email>`. Caddy gets Let's Encrypt certificates, and each client address gets its own on its first visit. Skip steps 10-16; edgecheck then expects ports 80 and 443 open.

**To take Cloudflare out again:**

1. Open the web ports: `ufw allow 80,443/tcp`.
2. Turn both records grey and wait 5 minutes.
3. Run `enable_tls.sh app.<domain> <acme-email>` without `--cloudflare`.

During those minutes, visitors who already have the new address still reach the server directly and see a certificate error. Use this path only in an emergency.

### Go live

18. **A real admin, then production mode** ([deploy/README.md Part D](../../deploy/README.md#part-d--create-a-real-admin-then-flip-to-production-mode)): a real admin with MFA, the seed admin switched off, `ENV=production`, restart.
19. **Backups:**
    - `sudo bash /opt/erp/deploy/install_backup_cron.sh`: nightly at 02:00 UTC, and one at once.
    - Prove one restores with `deploy/restore_drill.sh` ([backup-restore.md](backup-restore.md)).
    - A copy off the server: an S3-compatible bucket (Cloudflare R2) in the `OFFSITE_S3_*` lines ([owner checklist](owner-checklist.md)).
    - Keep a copy of the keys with the backups: `/etc/erp/erp.env` and `~erp/.config/wholeops_erp/*.local`.
    - Optional, in a quiet hour: point-in-time recovery, `sudo bash /opt/erp/deploy/install_pitr.sh` (restarts Postgres once).
20. **Daily cleanup:** `sudo bash /opt/erp/deploy/install_cleanup_cron.sh` (03:30 UTC, 09:00 in India: old rollbacks, logs, caches). Behind Cloudflare it also checks Cloudflare's address list (step 16).
21. **Alerts:** `OPS_ALERT_WEBHOOK_URL` (the owner's Telegram bot) and `OPS_ALERT_RESPONDER` in the env file, restart, then the alert drill (Admin Guide C.4).
22. **First client:** `tenantctl provision` (Admin Guide C.6). It answers at `<slug>.<domain>` at once.

### What app.wholeops.in has (2026-12-15)

| Steps | State |
|---|---|
| 1-2 Server and hardening | Done: key-only SSH, ufw, automatic updates, journald 100 MB, swap 512 MB, no snapd |
| 3 PostgreSQL | Done (14); roles not split (A2.5) |
| 4-7 Caddy, env file, unit, deploy | Done; locked-down unit; the clicks deploy to it |
| 8-17 Cloudflare in front | Done 2026-12-15: origin certificate to 2041, Full (strict), edgecheck 29 of 29 |
| 18 Production mode | Done; MFA enforced |
| 19 Backups | Nightly and the restore drill done. **No copy off the server yet**; PITR off |
| 20-21 Cleanup, alerts | Done (alerts to Telegram since 2026-12-13) |
| 22 Clients | `default`, `minn` |

### What installcheck checks

What the table checks: operating system, PostgreSQL version and reachability, free disk, memory, ports (app, 80, 443), clock (against a public time server), Caddy and OpenSSL, the domain's DNS, the live certificate, the secrets and the env file's permissions, the recorded upgrade channel, a writable backup folder, the restore script, and the release signature. Every FAIL and WARN row prints the exact next step. The exit code is 1 when anything FAILs.

Ports 80 and 443 need root to test. As a normal user those rows read WARN, not PASS.

**Upgrade channel.** `stable`, `candidate` or `hold` is written once to `UPGRADE_CHANNEL` in the env file and never overwritten. The Deploy click (gate D0d) reads it: a `hold` host takes no build, a `stable` host takes no candidate build (`release/channel.txt` says which a build is; default stable).

**Container image.** The repository has a `Dockerfile`; it has not been run for this check, so it is not part of the supported install path.

## Part 2 - The sandbox: create, rehearse, reset

A sandbox is a client flagged as one when it is made. It holds invented data only, and nothing it does leaves the server.

```
tenantctl sandbox-create -actor you -yes
tenantctl list                                  (SANDBOX column)
tenantctl sandbox-effects -tenant <id>          (what it would have sent)
tenantctl sandbox-reset -tenant <id> -reason "rehearsal over" -actor you -yes
```

- **Create** makes the client and fills it from the same seeded generator the performance laboratory uses (`-seed N`, default 1; the same seed always gives the same data). The admin password is shown once. Only the `small` shape is allowed on a real server; larger shapes need a scratch database.
- **Nothing goes out.** Email, SMS, webhooks, notifications, push, connector calls, extension hooks and the image drive are all stopped for a sandbox, whatever the server's own setting is. Each stopped call is recorded (`sandbox-effects`), so you can see what a live client would have sent. Nothing leaves the process.
- **Nothing real goes in.** No command copies a client's records into a sandbox. `tenantctl sandbox-copy` exists only to say so.
- **Reset** empties the sandbox and fills it again from the seed. Logins are kept. It refuses any client that is not a sandbox, and the database refuses to flag a client older than an hour as one, so a real client cannot be turned into a reset target. Reset needs no suspension or second approver because a sandbox holds only invented data; resetting a **real** client is the separate Stage 91 reset.
- **Marking.** A signed-in sandbox shows the existing top banner: "SIMULATED ENVIRONMENT (SANDBOX) - outside calls are OFF". The Platform console already lists it with a sandbox badge. A sandbox is suspended when its expiry passes; a reset gives it a new one.

### Rehearse before a connector goes live

When a client saves a channel, courier, payment or CRM connector credential, or switches one on, the audit log records one of:

- `CONNECTOR_REHEARSED` - a sandbox in this database has stopped a connector call in the last 90 days.
- `CONNECTOR_ENABLED_WITHOUT_REHEARSAL` (warning) - none has.
- `CONNECTOR_ENABLE_REFUSED` - none has, and the client turned on **Settings > Platform > Require a sandbox rehearsal**.

The setting is **Off** as shipped, so no existing client's behaviour changes: it only adds an audit row.

**Recommendation:** turn it on for a client once a sandbox rehearsal is part of its go-live (the first time it connects Shopify, a courier or a payment gateway). Run the rehearsal in a sandbox first, look at `sandbox-effects`, then switch the real connector on.
