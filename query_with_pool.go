package main

import (
	"database/sql"
	"log"
	"sync"
)

func queryWithPoolRoundRobin(wg *sync.WaitGroup, pool [50]*sql.Conn, index int) {
	defer wg.Done()

	conn := pool[index%len(pool)]
	if conn == nil {
		log.Printf("Pool connection is nil at index %d", index%len(pool))
		return
	}

	runQuery(conn)
}

func queryWithPool(wg *sync.WaitGroup, pool chan *sql.Conn) {
	defer wg.Done()
	conn := <-pool
	// Ensure the connection goes back into the pool when this query finishes!
	defer func() { pool <- conn }()

	runQuery(conn)
}
