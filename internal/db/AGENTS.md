# Database layer

```bash
go generate ./internal/db   # sqlc: queries -> internal/db/sqlc (generated, never edit)
```

- SQL only in `internal/db`, `store/sqlite`, `migrate`, and `legacy`. Business code never builds queries or sees `sql.Null*`.
- Repository speaks plain Go: `time.Time`, pointers for optionals, `money.Money`, nil for no row, bool for "changed a row". Decides nothing. Rules and clock (handed `now`) stay in business code.
- Package imports only own repository. Other area's rows come through that area's package. Exceptions: `reports`, `seed`.
- Use sqlc for new queries and `db/dbtest` for query tests. Handwrite dynamic SQL in `internal/db/filter` for transaction filters and in `internal/db/reports` for report queries.
- Server queries touch only server tables, space queries only space tables. Keep SQL Postgres-compatible.
- sqlc sqlite: use each `narg` once per query (COALESCE/CASE), never `OR col = ?N`. Driver counts every `?`.
