---
name: deploy-vm
description: Deploying this app to a Linux server - a static binary built by GitHub Actions and published as a GitHub Release on every production tag, a pull-based deploy agent on the server (systemd timer, checksum, health check, rollback), the hardened systemd unit, Caddy in front, Postgres on the same server, secrets, backups, and adding staging. Use when setting up or changing deployment, the server, or releases.
---

# Deploying to a Linux Server

Deployment is set up once per app, when the user asks for it; the template's setup does not do it. The flow:

1. `mem promote production` pushes `main` with a `vYYYY.MM.DD.N` tag.
2. The tag triggers `.github/workflows/release.yml`: lint, test, `mise run build:linux`, then a GitHub Release with `app-linux-amd64` and `sha256sums.txt`.
3. On the server, `APP-deploy.timer` runs `pull.sh` every minute. When the latest release is newer than the installed one, it downloads it, checks the checksum, switches `/opt/APP/current` to it and restarts the service. If `/healthz` does not report the new version within 60 seconds, it switches back.

The server only needs outbound HTTPS to `api.github.com` and GitHub's release downloads; nothing on GitHub can reach it. This skill's `files/` holds the workflow, the deploy script, the systemd units and a Caddyfile. Replace `APP` with the app's name everywhere.

**Not yet exercised end to end:** the release workflow and `pull.sh` were checked for syntax but have not run against a real repository and server. Watch the first deploy closely.

## One-time server setup (Debian or Ubuntu)

Ask the user for the server, its domain, and whether TLS comes from Let's Encrypt or the company's CA. These steps need root on the server; they are the user's to run, or yours over SSH only if they say so.

```sh
apt install postgresql caddy jq curl
install -d -m 0755 /opt/APP/releases
install -d -m 0700 /etc/APP
cp pull.sh /opt/APP/pull.sh && chmod 0755 /opt/APP/pull.sh
cp APP.service APP-deploy.service APP-deploy.timer /etc/systemd/system/
```

- **`/etc/APP/deploy.env`:** `REPO=owner/name` and `APP=APP`.
- **`/etc/APP/github-token`:** a fine-grained GitHub token with read-only access to the repository's Contents (enough for releases), mode 0600. The user creates it.
- **`/etc/APP/env`,** mode 0600: the production settings (`config` skill): `APP_ENV=production`, `APP_URL=https://<domain>`, `DATABASE_URL`, `SUPER_ADMIN_*`. Generate the database password and keep it out of the conversation.
- **The database, before the first deploy:** the app cannot start without it, and the deploy agent rolls back a release that does not become healthy. No app binary is on the server yet, so create the login and database with `psql` as the `postgres` OS user, using the user, password and database name from `DATABASE_URL` in `/etc/APP/env`:

  ```sh
  runuser -u postgres -- psql -v ON_ERROR_STOP=1 -c "CREATE ROLE <user> LOGIN PASSWORD '<password>'" -c "CREATE DATABASE <database> OWNER <user>"
  ```

  This is what `app db-init` does in development. The app migrates its schema at its first start.
- **Caddy:** add the site from `Caddyfile` and `systemctl reload caddy`. `lb_try_duration 5s` holds requests during the one-second restart of a deploy.
- **Start:** `systemctl daemon-reload && systemctl enable --now APP-deploy.timer`. The first tick installs the latest release and starts `APP.service`. Run `systemctl enable APP` so it starts at boot.

## The service

`APP.service` runs the binary as a dynamic, unprivileged user, with the filesystem read-only except its `StateDirectory` (`/var/lib/APP`), no home access, and private `/tmp`. The app listens on `127.0.0.1:8080` (`HTTP_ADDR`), behind Caddy. Logs are JSON lines in the journal: `journalctl -u APP -f`. On SIGTERM the app stops accepting requests and finishes in-flight ones within 10 seconds.

## Operations

- **Status:** `systemctl status APP APP-deploy.timer`; the last deploy is in `journalctl -u APP-deploy`.
- **Roll back:** point `/opt/APP/current` at an earlier folder in `/opt/APP/releases` and `systemctl restart APP`. Migrations are additive, so the older binary runs on the newer schema. The timer reinstalls the latest release on its next tick, so stop it first (`systemctl stop APP-deploy.timer`) and start it again once a fixed release is out.
- **Change a setting:** edit `/etc/APP/env`, then `systemctl restart APP`.
- **Rotate the super admin's password:** change `SUPER_ADMIN_PASSWORD` in `/etc/APP/env` and restart.
- **Backups:** a nightly `pg_dump -Fc` of the app's database, copied off the server. A systemd timer that runs as `postgres` and writes to a mounted backup volume or uploads to object storage is enough. Test a restore into a scratch database once.

## Staging

Add staging when the user wants previews: a second service (`APP-staging`) on the same server, with its own database, `HTTP_ADDR` (`127.0.0.1:8081`), env file and domain. Its deploy agent follows mem's `test` branch instead of releases: a workflow on push to `test` uploads the build as a release named `staging`, and the staging `pull.sh` reads that release by tag instead of `releases/latest`.
