# openIMIS Custom (Go + Vite)

A custom REST API (Go) and SPA (Vite/React/TS) that talks to an existing
openIMIS database. Postgres now; swap to MSSQL by changing two env vars.

```
custom-app/
├── backend/       Go REST API (chi, pgx/go-mssqldb, JWT)
├── frontend/      Vite + React + TS + React Query
└── docker-compose.yml
```

## Why this stack

- **Go** + `database/sql` with a dialect wrapper → raw SQL, no ORM magic, same
  repo code works for Postgres *and* MSSQL.
- **JWT** auth that verifies openIMIS's Django-style `pbkdf2_sha256` password
  hashes, so existing `tblUsers` rows log in unchanged.
- **REST** with cursor-friendly `?page=&pageSize=&q=` pagination — no GraphQL.

## Run (Postgres, dev)

Backend:
```bash
cd backend
cp .env.example .env          # edit DB_DSN to point at your openIMIS DB
go mod tidy
go run ./cmd/api
```

Frontend (separate terminal):
```bash
cd frontend
npm install
npm run dev                   # http://localhost:5173 (proxies /api → :8080)
```

## Switching to MSSQL later

Only two env vars change — no code edits:

```env
DB_DRIVER=mssql
DB_DSN=sqlserver://sa:YourStrong%40Passw0rd@localhost:1433?database=IMIS&encrypt=disable
```

The `db` package rebinds `?` placeholders to `@p1, @p2...` and switches
pagination from `LIMIT/OFFSET` to `OFFSET ... ROWS FETCH NEXT ... ROWS ONLY`.
Identifier quoting (`"Foo"` vs `[Foo]`) is also dialect-aware.

## REST endpoints

| Method | Path                                       | Auth | Notes                              |
|--------|--------------------------------------------|------|------------------------------------|
| POST   | `/api/v1/auth/login`                       | no   | `{username, password}` → `{token}` |
| GET    | `/api/v1/me`                               | yes  | current user                       |
| GET    | `/api/v1/insurees?page=1&pageSize=20&q=`   | yes  | paginated list                     |
| GET    | `/api/v1/claims?page=1&pageSize=20&q=`     | yes  | paginated list with HF + insuree   |
| GET    | `/health`                                  | no   | liveness                           |

All paginated responses share this shape:

```json
{ "items": [...], "total": 1234, "page": 1, "pageSize": 20, "totalPages": 62 }
```

## openIMIS schema notes the code relies on

- Soft-delete via `ValidityTo IS NULL` (every list query filters on this).
- CamelCase identifiers preserved by double-quoting on Postgres, brackets on
  MSSQL.
- Passwords in `tblUsers.StoredPassword` use Django PBKDF2-SHA256; new users
  written by this app use bcrypt with a `bcrypt$` prefix so both formats
  coexist.

## Next steps

- Add write endpoints (POST/PUT) for claims & insurees using the same dialect
  helpers.
- Add per-user RBAC by joining `tblUserRole` / `tblRoleRight`.
- Add a Dockerfile for the frontend and wire it into `docker-compose.yml`
  behind nginx when you're ready to ship.
```
