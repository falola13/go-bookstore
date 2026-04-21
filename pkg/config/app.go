package config

import (
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	db *gorm.DB
)

func Connect() {
	// OLD: "root:Falolafemi/simplerest?charset=utf8&parseTime=True&loc=Local"
	// NEW:
	dsn := "root:Falolafemi@tcp(127.0.0.1:3306)/bookstore?charset=utf8&parseTime=True&loc=Local"

	d, err := gorm.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}
	db = d
}

func GetDB() *gorm.DB {
	return db
}
