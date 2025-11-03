package database

import (
	"database/sql"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Connect() (*sql.DB, error) {
	config 	     := mysql.NewConfig()
	config.User   = os.Getenv("DB_USER")
	config.Passwd = os.Getenv("DB_PASS")
	config.Net    = "tcp"
	config.Addr   = os.Getenv("DB_HOST")
	config.DBName = os.Getenv("DB_NAME")
	
	database, err := sql.Open("mysql", config.FormatDSN()+"?parseTime=true")
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	err = database.Ping()
	if err != nil {
		return nil, err
	}

	return database, nil
}

func Start() (error) {
	var err error
	
	DB, err = Connect()
	if err != nil {
		return err
	}
	return nil
}	

func GetDB() (*sql.DB) {
	return DB
}

func StartNew() (*sql.DB, error) {
	database, err := Connect()
	if err != nil {
		return nil, err
	}
	return database, nil
}