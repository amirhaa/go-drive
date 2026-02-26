package psql

import (
	"log"
	"log/slog"
	"sync"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	_db    *gorm.DB
	dbOnce sync.Once
)

func GetDB() *gorm.DB {
	dbOnce.Do(func() {
		dsn := "host=localhost user=postgres password=postgres dbname=drive_auth port=5432 sslmode=disable TimeZone=Asia/Tehran"
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatalf("could opne connection to postgres: %v", err)
		}

		slog.Info("successfully opnened postgres connection")
		_db = db
	})

	return _db
}
