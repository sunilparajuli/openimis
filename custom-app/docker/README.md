# Docker setup

Two services run by default; a third (local Postgres) is opt-in.

| Service    | Default? | Port (host) | Purpose                            |
|------------|----------|-------------|------------------------------------|
| `api`      | yes      | `8080`      | Go REST API                        |
| `web`      | yes      | `8081`      | nginx + built SPA, proxies `/api`  |
| `postgres` | profile  | `5432`      | Bundled local DB (only if you want)|

The default DB is whatever `DB_DSN` in `.env` points at — currently the
Aiven-hosted openIMIS Postgres.

## 1. Run

```bash
cd custom-app/docker
docker compose up -d --build
```

Open:

- App  → http://localhost:8081
- API health → http://localhost:8080/health

The API talks to the Aiven DB over `sslmode=require` — no local DB container
is started.

## 2. Want a local DB instead?

```bash
docker compose --profile local-db up -d --build
# then point DB_DSN at it:
#   DB_DSN=postgres://IMISuser:IMISuser%40123@postgres:5432/IMIS?sslmode=disable
```

Drop openIMIS schema dumps into `docker/initdb/` *before* the first start;
they auto-load on the empty volume.

## 3. Switch to MSSQL

Edit `.env`:

```env
DB_DRIVER=mssql
DB_DSN=sqlserver://sa:YourStrong%40Passw0rd@host.docker.internal:1433?database=IMIS&encrypt=disable
```

Then `docker compose up -d --force-recreate api` — no rebuild needed.

## 4. Useful commands

```bash
make up          # build + start
make logs        # follow logs
make ps          # status
make down        # stop
make clean       # stop + delete local DB volume
```

## 5. Troubleshooting

- **`relation "tblUsers" does not exist`** — your openIMIS DB uses
  lowercase identifiers (some forks `lower_snake_case` everything). Either
  re-load with quoted CamelCase, or change the queries in
  `backend/internal/repo/*.go` to lowercase.
- **Login returns 401** — user exists but the hash format isn't supported.
  We handle Django `pbkdf2_sha256$…`, bcrypt, and dev plaintext.
- **`ping postgres: ...`** on startup — the Aiven host/port isn't reachable
  from the container. Test with
  `docker compose exec api wget -qO- https://pg-openimis-...:28070` (it
  won't 200, but the TCP connect tells you if it's reachable).
- **CORS error** — you're hitting the API directly on `:8080` from
  somewhere other than `localhost:8081`. Add the origin to `CORS_ORIGINS`.
