package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	// "lib/pq"
)


func InitDB() *sql.DB{
	connStr := os.Getenv("DB_CONN")

	// var username string
	var err error
	db, err := sql.Open("postgres", connStr)
	if err != nil{
		log.Fatal("Error Opening Database!", err)
	}
	
	err = db.Ping()
	if err != nil{
		log.Fatal("Cannot Connect to Database: ", err)
	}

	fmt.Println("✅ Connected to Postgresql Database")

	return db
}