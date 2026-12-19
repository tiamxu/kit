package sql

import (
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func TestMySQLSourcePreservesDriverCredentials(t *testing.T) {
	for _, tc := range []struct {
		name, username, password, wantUser, wantAddress string
		port                                            int
	}{
		{name: "ordinary", username: "fixture_user", password: "fixture_value", wantUser: "fixture_user", wantAddress: "localhost:3306"},
		{name: "reserved characters", username: "fixture@+% user", password: "fixture@:+% /?&#value", wantUser: "fixture@+% user", wantAddress: "localhost:3306"},
		{name: "unicode", username: "测试用户", password: "测试值@+%", wantUser: "测试用户", wantAddress: "localhost:3306"},
		{name: "empty password", username: "fixture_user", wantUser: "fixture_user", wantAddress: "localhost:3306"},
		{name: "default user", wantUser: "root", wantAddress: "localhost:3306"},
		{name: "custom port", username: "fixture_user", password: "fixture_value", port: 13306, wantUser: "fixture_user", wantAddress: "localhost:13306"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Driver: "mysql", Host: "localhost", Database: "app", Username: tc.username, Password: tc.password, Port: tc.port}
			dsn, err := cfg.Source()
			if err != nil {
				t.Fatalf("Source returned error: %v", err)
			}
			parsed, err := mysql.ParseDSN(dsn)
			if err != nil {
				t.Fatal("MySQL driver rejected generated DSN")
			}
			if parsed.User != tc.wantUser {
				t.Error("DSN changed username")
			}
			if parsed.Passwd != tc.password {
				t.Error("DSN changed password")
			}
			if parsed.Net != "tcp" || parsed.Addr != tc.wantAddress || parsed.DBName != "app" {
				t.Error("DSN changed connection target")
			}
			if !parsed.ParseTime || !parsed.InterpolateParams || parsed.Loc != time.Local || parsed.Params["charset"] != "utf8mb4" {
				t.Error("DSN changed existing connection options")
			}
			if !parsed.AllowNativePasswords || !parsed.CheckConnLiveness {
				t.Error("DSN changed driver authentication or connection defaults")
			}
		})
	}
}

func TestMySQLSourceAppliesReadWriteTimeouts(t *testing.T) {
	for _, tc := range []struct {
		name                string
		read, write         int
		wantRead, wantWrite time.Duration
	}{
		{name: "unset"},
		{name: "read only", read: 7, wantRead: 7 * time.Second},
		{name: "write only", write: 11, wantWrite: 11 * time.Second},
		{name: "both", read: 7, write: 11, wantRead: 7 * time.Second, wantWrite: 11 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Driver: "mysql", Host: "localhost", Database: "app", ReadTimeout: tc.read, WriteTimeout: tc.write}
			dsn, err := cfg.Source()
			if err != nil {
				t.Fatalf("Source returned error: %v", err)
			}
			parsed, err := mysql.ParseDSN(dsn)
			if err != nil {
				t.Fatal("MySQL driver rejected generated DSN")
			}
			if parsed.ReadTimeout != tc.wantRead || parsed.WriteTimeout != tc.wantWrite {
				t.Fatalf("driver timeouts = (%s, %s), want (%s, %s)", parsed.ReadTimeout, parsed.WriteTimeout, tc.wantRead, tc.wantWrite)
			}
		})
	}
}

func TestMySQLSourceRejectsNegativeTimeouts(t *testing.T) {
	for _, tc := range []struct {
		name        string
		read, write int
	}{
		{name: "negative read", read: -1},
		{name: "negative write", write: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Driver: "mysql", Host: "localhost", Database: "app", ReadTimeout: tc.read, WriteTimeout: tc.write}
			if dsn, err := cfg.Source(); err == nil || dsn != "" {
				t.Fatal("Source must reject a negative timeout without returning a DSN")
			}
		})
	}
}

func TestClickHouseSourceIncludesEscapedPassword(t *testing.T) {
	cfg := &Config{
		Driver:   "clickhouse",
		Host:     "localhost",
		Database: "analytics",
		Username: "user@name",
		Password: "p@ss word",
	}

	dsn, err := cfg.Source()
	if err != nil {
		t.Fatalf("Source returned error: %v", err)
	}

	for _, want := range []string{
		"username=user%40name",
		"password=p%40ss+word",
		"database=analytics",
		"read_timeout=10",
		"write_timeout=10",
	} {
		if !strings.Contains(dsn, want) {
			t.Fatalf("clickhouse dsn %q missing %q", dsn, want)
		}
	}
}
