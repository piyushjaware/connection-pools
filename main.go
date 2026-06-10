package main

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	// The underscore import registers the MySQL driver with the database/sql package
	// When you use an underscore import, Go executes that package's init() function exactly once when your program starts up [1].
	_ "github.com/go-sql-driver/mysql"
)

func main() {

	var wg sync.WaitGroup
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:3306)/testdb")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	concurrency := 200 * 10

	//*********** Test without pool ***********

	//for i := 0; i < concurrency; i++ {
	//	wg.Add(1)
	//	go queryWithoutPool(db, &wg)
	//}

	// *********** Test with pool ***********

	//pool := createPoolArray(db)
	pool := createPoolWithChannel(db)

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go queryWithPool(&wg, pool)
		//go queryWithPoolRoundRobin(&wg, pool, i)
	}

	wg.Wait()
	log.Printf("Elapsed time: %s\n", time.Since(start))
}

func createPoolWithChannel(db *sql.DB) chan *sql.Conn {
	connChan := make(chan *sql.Conn, 50)
	for i := 0; i < 50; i++ {
		conn, err := db.Conn(context.Background())
		if err != nil {
			log.Printf("Failed to get connection from MySQL: %v\n", err)
			return connChan
		}
		connChan <- conn
	}
	return connChan
}

func createPoolArray(db *sql.DB) [50]*sql.Conn {
	var pool [50]*sql.Conn

	for i := 0; i < len(pool); i++ {
		conn, err := db.Conn(context.Background())
		if err != nil {
			log.Printf("Failed to get connection from MySQL: %v\n", err)
			return pool
		}
		pool[i] = conn
	}
	return pool
}
