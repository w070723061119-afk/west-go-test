package config

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func initDatabase() {
	db, err := gorm.Open(mysql.Open(AppConfig.Database.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Error connecting to database:%v", err)
	}
	sql, err := db.DB()
	if err != nil {
		log.Fatalf("Error getting database instance:%v", err)
	}
	sql.SetMaxIdleConns(AppConfig.Database.MaxIdleConns)
	sql.SetMaxOpenConns(AppConfig.Database.MaxOpenCons)
	DB = db
}
