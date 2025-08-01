package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"sync"
)

var (
	conn *gorm.DB
	once sync.Once
)

func GetInstance() *gorm.DB {
	once.Do(func() {
		dsn := "host=localhost user=postgres password=aA123!@# dbname=fees port=5432 sslmode=disable"
		var err error
		conn, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatalf("failed to connect to database: %v", err)
		}
	})

	return conn
}
