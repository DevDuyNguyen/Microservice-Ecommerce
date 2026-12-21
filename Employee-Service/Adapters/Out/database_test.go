package OutputAdapters

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
)

// Tests that need a real Postgres read its address from TEST_DSN and are skipped without it.
func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		t.Skip("TEST_DSN is not set, skipping test that needs Postgres")
	}
	return dsn
}

// Creates the tables from SQL/Create-Data.sql in a new schema that is dropped after the test,
// so existing tables of the database are never touched.
func newTestDatabase(t *testing.T) *DatabaseManager {
	t.Helper()
	db, err := sql.Open("pgx", testDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1) // search_path belongs to one connection, so keep using the same one
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { db.Close() })

	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if _, err := db.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Errorf("cannot drop schema %s: %v", schema, err)
		}
	})
	// only the test schema: without it queries must fail instead of using the real tables
	if _, err := db.Exec("SET search_path TO " + schema); err != nil {
		t.Fatal(err)
	}

	tables, err := os.ReadFile("../../SQL/Create-Data.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(tables)); err != nil {
		t.Fatal(err)
	}
	return &DatabaseManager{db: db}
}

func TestConnectToDatabase_Success(t *testing.T) {
	t.Setenv("DSN", testDSN(t))
	t.Setenv("DRIVER_NAME", "pgx")
	t.Setenv("WaitTimeInSecondEnv", "0")
	t.Setenv("RepeatTime", "1")

	dbMgr, err := NewDatabaseManager()
	if err != nil {
		t.Fatal(err)
	}
	if err := dbMgr.ConnectToDatabase(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer dbMgr.GetDBConnection().Close()
	if err := dbMgr.GetDBConnection().Ping(); err != nil {
		t.Errorf("connection is not usable: %v", err)
	}
}

func TestConnectToDatabase_Unreachable(t *testing.T) {
	t.Setenv("DSN", "host=127.0.0.1 port=1 user=x password=x dbname=x sslmode=disable connect_timeout=1")
	t.Setenv("DRIVER_NAME", "pgx")
	t.Setenv("WaitTimeInSecondEnv", "0")
	t.Setenv("RepeatTime", "2")

	dbMgr := &DatabaseManager{}
	if err := dbMgr.ConnectToDatabase(); !errors.Is(err, ErrCanNotConnectToDB) {
		t.Errorf("error = %v, want ErrCanNotConnectToDB", err)
	}
	if dbMgr.GetDBConnection() != nil {
		t.Error("a connection was kept although connecting failed")
	}
}

func TestConnectToDatabase_InvalidConfig(t *testing.T) {
	for _, name := range []string{"WaitTimeInSecondEnv", "RepeatTime"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("WaitTimeInSecondEnv", "0")
			t.Setenv("RepeatTime", "1")
			t.Setenv(name, "abc")
			err := (&DatabaseManager{}).ConnectToDatabase()
			if err == nil || errors.Is(err, ErrCanNotConnectToDB) {
				t.Errorf("error = %v, want a configuration error", err)
			}
		})
	}
}
