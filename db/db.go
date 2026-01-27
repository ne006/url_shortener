package db

import (
	"gorm.io/driver/sqlite"
  "gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"fmt"
)

var db *gorm.DB
var err error

func DB() *gorm.DB {
	if db == nil {
		connString, csSet := os.LookupEnv("DB_URL")

		if !csSet || connString == "" {
			panic("DB_URL not set")
		}

		db, err = gorm.Open(sqlite.Open(connString), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		
		if err != nil {
			panic(fmt.Sprintf("failed to connect database: %v", err))
		}
	}

	return db
}

func Automigrate(model any){
	if db == nil {
		db = DB()
	}
	// Migrate the schema
	db.AutoMigrate(model)
}
