package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

type application struct {
	db *sql.DB
}

func main() {
	dsn := "postgres://holiday:password@localhost:5432/holiday?sslmode=disable"

	db, err := openDB(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := &application{db: db}

	mux := app.routes()

	log.Println("Server running on :4000")

	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
