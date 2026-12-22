package sql_test

import (
	"strings"
	"testing"

	anvilsql "github.com/Kabhyan-Technologies/Anvil/adapters/driven/sql"
)

func TestConfigDSN(t *testing.T) {
	sqliteDSN, err := (anvilsql.Config{
		Dialect:  anvilsql.DialectSQLite,
		Database: "storage/app.db",
	}).DSN()
	if err != nil || sqliteDSN != "storage/app.db" {
		t.Fatalf("unexpected sqlite DSN: %q err=%v", sqliteDSN, err)
	}

	mysqlDSN, err := (anvilsql.Config{
		Dialect:  anvilsql.DialectMySQL,
		Username: "root",
		Password: "secret",
		Database: "anvil",
	}).DSN()
	if err != nil || !strings.Contains(mysqlDSN, "parseTime=true") || !strings.Contains(mysqlDSN, "utf8mb4") {
		t.Fatalf("unexpected mysql DSN: %q err=%v", mysqlDSN, err)
	}

	pgDSN, err := (anvilsql.Config{
		Dialect:  anvilsql.DialectPostgres,
		Username: "anvil",
		Password: "pw",
		Database: "appdb",
	}).DSN()
	if err != nil || !strings.HasPrefix(pgDSN, "postgres://") {
		t.Fatalf("unexpected postgres DSN: %q err=%v", pgDSN, err)
	}
}
