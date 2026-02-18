package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	connStr := "host=localhost port=5432 user=app password=app dbname=kakeibo sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("DB接続失敗:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("DB疎通失敗:", err)
	}

	log.Println("DB接続成功")
}
