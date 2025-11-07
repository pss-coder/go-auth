package models

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Holds our database connection
// configuration values
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// global instance to store database connection
var DB *gorm.DB

// initilise the database connection
func InitDB(cfg Config) {

	// generate data source naeme
	dsn := fmt.Sprintf("host=%s user=%s dbname=%s password=%s port=%s sslmode=%s", cfg.Host, cfg.User, cfg.DBName, cfg.Password, cfg.Port, cfg.SSLMode)

	// open connection to postgreSQL using GORM Library
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// migrate the database - AKA creates the tables if it does not exist
	if err := db.AutoMigrate(&User{}); err != nil {
		panic(err)
	}

	fmt.Println("Migrated database")
	DB = db // assign the database connection to the global variable
}
