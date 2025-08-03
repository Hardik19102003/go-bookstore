package config

import (
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql" // Import MySQL
)

var (
	// DB is the global database connection
	db *gorm.DB
)

func Connect(){
    d, err := gorm.Open("mysql", "hardikpatel:1billion%Sure@/simplerest?charset=utf8&parseTime=True&loc=Local")
    if err != nil {
        panic(err) // Print the real error
    }
    db = d
}

func GetDB() *gorm.DB {
	if db == nil {
		panic("Database connection is not initialized")
	}
	return db
}
