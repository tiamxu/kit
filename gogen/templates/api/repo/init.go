package repo

import (
	"github.com/tiamxu/kit/sql"
)

var DB *sql.DB

func Init(cfg *sql.Config) error {
	db, err := sql.Connect(cfg)
	if err != nil {
		return err
	}
	DB = db
	return nil
}

func IsNoRows(err error) bool {
	return sql.IsNoRows(err)
}

// Close 在 HTTP 服务停止后释放连接池。
func Close() error {
	if DB == nil {
		return nil
	}
	err := DB.Close()
	DB = nil
	return err
}
