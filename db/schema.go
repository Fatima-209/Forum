package db
import (
	"database/sql"

	"fmt"
	"log"	
	"os"
	_ "github.com/mattn/go-sqlite3" 
)
var DB *sql.DB
func InitDB() (*sql.DB, error) {
	var err error
	DB, err := sql.Open("sqlite3", "./forum.db")
	if err != nil {
		log.Fatal(err)
	}
	_, err = DB.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Fatal("Failed to enable foreign keys:", err)
	}
	schema, err := os.ReadFile("./db/schema.sql")
	if err != nil {
		log.Fatal("Failed to read schema.sql:", err)
	}
	_, err = DB.Exec(string(schema))
	if err != nil {
		log.Fatal("Failed to execute schema:", err)
	}
	fmt.Println("Database initialized successfully.")
	return DB, nil
}