package sql

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	// 注册常用驱动
	_ "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

type Config struct {
	Driver          string `yaml:"driver" json:"driver"`
	Database        string `yaml:"database" json:"database"`
	Username        string `yaml:"username" json:"username"`
	Password        string `yaml:"password" json:"-"`
	Host            string `yaml:"host" json:"host"`
	Port            int    `yaml:"port" json:"port"`
	MaxIdleConns    int    `yaml:"max_idle_conns" json:"max_idle_conns"`
	MaxOpenConns    int    `yaml:"max_open_conns" json:"max_open_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" json:"conn_max_lifetime"`
	ConnMaxIdleTime int    `yaml:"conn_max_idle_time" json:"conn_max_idle_time"`
	ReadTimeout     int    `yaml:"read_timeout" json:"read_timeout"`
	WriteTimeout    int    `yaml:"write_timeout" json:"write_timeout"`
}

func (cfg *Config) Validate() error {
	if cfg.Driver == "" {
		return fmt.Errorf("sql: driver is required")
	}
	supportedDrivers := map[string]bool{
		"mysql": true, "postgres": true, "clickhouse": true,
	}
	if !supportedDrivers[strings.ToLower(cfg.Driver)] {
		return fmt.Errorf("sql: unsupported driver %q, supported: mysql, postgres, clickhouse", cfg.Driver)
	}
	if cfg.Host == "" {
		return fmt.Errorf("sql: host is required")
	}
	if cfg.Database == "" {
		return fmt.Errorf("sql: database is required")
	}
	return nil
}

func (cfg *Config) Source() (string, error) {
	switch strings.ToLower(cfg.Driver) {
	case "mysql":
		if cfg.ReadTimeout < 0 || cfg.WriteTimeout < 0 {
			return "", fmt.Errorf("sql: mysql read_timeout and write_timeout must be non-negative")
		}
		return cfg.mysqlSource(), nil
	case "postgres":
		return cfg.postgresSource(), nil
	case "clickhouse":
		return cfg.clickHouseSource(), nil
	default:
		return "", fmt.Errorf("sql: unsupported driver %q", cfg.Driver)
	}
}

func (cfg *Config) mysqlSource() string {
	username := cfg.Username
	if username == "" {
		username = "root"
	}
	port := cfg.Port
	if port == 0 {
		port = 3306
	}
	driverConfig := mysql.NewConfig()
	driverConfig.User = username
	driverConfig.Passwd = cfg.Password
	driverConfig.Net = "tcp"
	driverConfig.Addr = fmt.Sprintf("%s:%d", cfg.Host, port)
	driverConfig.DBName = cfg.Database
	driverConfig.ParseTime = true
	driverConfig.Loc = time.Local
	driverConfig.InterpolateParams = true
	driverConfig.ReadTimeout = time.Duration(cfg.ReadTimeout) * time.Second
	driverConfig.WriteTimeout = time.Duration(cfg.WriteTimeout) * time.Second
	driverConfig.Params = map[string]string{"charset": "utf8mb4"}
	return driverConfig.FormatDSN()
}

func (cfg *Config) postgresSource() string {
	port := cfg.Port
	if port == 0 {
		port = 5432
	}
	u := &url.URL{
		Scheme:   "postgres",
		Host:     fmt.Sprintf("%s:%d", cfg.Host, port),
		Path:     "/" + cfg.Database,
		RawQuery: url.Values{"sslmode": []string{"disable"}}.Encode(),
	}
	if cfg.Password != "" {
		u.User = url.UserPassword(cfg.Username, cfg.Password)
	} else if cfg.Username != "" {
		u.User = url.User(cfg.Username)
	}
	return u.String()
}

func (cfg *Config) clickHouseSource() string {
	readTimeout := cfg.ReadTimeout
	if readTimeout == 0 {
		readTimeout = 10
	}
	writeTimeout := cfg.WriteTimeout
	if writeTimeout == 0 {
		writeTimeout = 10
	}
	port := cfg.Port
	if port == 0 {
		port = 9000
	}
	values := url.Values{}
	values.Set("username", cfg.Username)
	if cfg.Password != "" {
		values.Set("password", cfg.Password)
	}
	values.Set("database", cfg.Database)
	values.Set("read_timeout", fmt.Sprintf("%d", readTimeout))
	values.Set("write_timeout", fmt.Sprintf("%d", writeTimeout))
	return fmt.Sprintf("clickhouse://%s:%d?%s", cfg.Host, port, values.Encode())
}
