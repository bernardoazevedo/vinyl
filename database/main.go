package database

import (
	"database/sql"
	"log"
	"os"
	"github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Connect() (error) {
	config 	     := mysql.NewConfig()
	config.User   = os.Getenv("DB_USER")
	config.Passwd = os.Getenv("DB_PASS")
	config.Net    = "tcp"
	config.Addr   = os.Getenv("DB_HOST")
	config.DBName = os.Getenv("DB_NAME")
	
	database, err := sql.Open("mysql", config.FormatDSN()+"?parseTime=true")
	if err != nil {
		log.Fatal(err)
		return err
	}

	DB = database
	return nil
}

func GetDB() (*sql.DB) {
	return DB
}