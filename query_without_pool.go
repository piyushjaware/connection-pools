package main

import (
	"context"
	"database/sql"
	"log"
	"sync"
)

func queryWithoutPool(db *sql.DB, wg *sync.WaitGroup) {
	defer wg.Done()

	conn, err := db.Conn(context.Background())
	if err != nil {
		log.Printf("Failed to get connection from MySQL: %v\n", err)
		return
	}
	defer conn.Close()

	runQuery(conn)
}
