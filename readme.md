# Connection Pools


### Goals

- Run concurrent queries without connection pool
- Run the same program with same load with connection pool

#### Query

```go

func runQuery(conn *sql.Conn) {

	var result int
	err := conn.QueryRowContext(context.Background(), "SELECT SLEEP(.5)").Scan(&result)
	if err != nil {
		log.Printf("Query failed: %v\n", err)
		return
	}
	log.Println("Query succeeded")

}
```

## Without Connection Pool

concurrency 1000

```go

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
```

!image.png

Runs into `1040: Too many connections`

## Connection Pool with Array

Pool of 50 for concurrency 1000

```go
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
```

```go
func queryWithPoolRoundRobin(wg *sync.WaitGroup, pool [50]*sql.Conn, index int) {
	defer wg.Done()

	conn := pool[index%len(pool)]
	if conn == nil {
		log.Printf("Pool connection is nil at index %d", index%len(pool))
		return
	}

	runQuery(conn)
}

```

Almost all queries succeed but some do run into issues

!image.png

Elapsed time: 10.124644167s

Why round robin assignment doesn’t work?

- **No Concurrency Isolation**: If `index 0` and `index 5` execute at the exact same microsecond, they will both be assigned to `pool[0]`. This will instantly trigger your **"Commands out of sync"** error because two goroutines are trying to talk over the exact same physical socket wire simultaneously.
- **No Queueing**: It does not care if a connection is currently busy or idle. It blindly forces the query onto that slot.

Basically the queries run on existing connections without waiting for the connection to be free for another query. To avoid this, the query_run routine must block for a conn object to be released by other routine. Thus we simply have to use a channel to store connections.



## Connection Pool with Channel

```go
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
```

```go
func queryWithPool(wg *sync.WaitGroup, pool chan *sql.Conn) {
	defer wg.Done()
	conn := <-pool
	// Ensure the connection goes back into the pool when this query finishes!
	defer func() { pool <- conn }()

	runQuery(conn)
}

```

Zero Errors

!image.png

Time Taken :  10 s

Not a single eror for even 2000 concurrent requests

Basically, the connection poll is not only optimizing usage of resources, it also making the program more resilient by holding on to teh requests in memory and throwing at the db at a controlled rate.