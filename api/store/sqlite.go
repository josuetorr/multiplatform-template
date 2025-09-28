package store

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InitSqlite() (*sql.DB, func()) {
	db, err := sql.Open("sqlite3", "./brain.db")
	if err != nil {
		log.Fatalf("unable to open connection to sqlite3 db. Err: %s\n", err)
	}
	return db, func() {
		err := db.Close()
		if err != nil {
			log.Fatalf("Sqlite3: failed to close connections to database. Error: %s\n", err)
		}
	}
}
