# Postgres init scripts

Any `.sql` or `.sh` file dropped in this folder runs **once**, when the
`postgres` container first creates an empty data volume.

Use this to load your openIMIS Postgres schema dump, e.g.:

```
docker/initdb/
  01_openimis_schema.sql      # the official openIMIS Postgres schema
  02_seed_user.sql            # optional: create a test login
```

If you need to re-run them, drop the volume:

```bash
docker compose -f docker/docker-compose.yml down -v
```

If you're pointing the API at an **existing** openIMIS DB via `DB_DSN`,
this folder is irrelevant — leave it empty.
