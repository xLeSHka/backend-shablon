package prod_26_ind1

import "embed"

//go:embed sql/migrations/postgres/*.sql
var PostgresMigrations embed.FS

//go:embed sql/migrations/clickhouse/*.sql
var ClickHouseMigrations embed.FS
