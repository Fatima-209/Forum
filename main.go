package main

import (
	"go-forum/db"
	"log"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	_, err := db.InitDB()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
}
