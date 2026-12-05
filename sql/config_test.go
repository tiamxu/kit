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
