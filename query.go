package main

import (
	"context"
	"database/sql"
	"log"
)

func runQuery(conn *sql.Conn) {

	var result int
	err := conn.QueryRowContext(context.Background(), "SELECT SLEEP(.5)").Scan(&result)
	if err != nil {
		log.Printf("Query failed: %v\n", err)
		return
	}
	log.Println("Query succeeded")
}
