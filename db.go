package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq" //blank identifier import, import package but directly use it
)

type DBGroup struct {
	Primary *sql.DB // pointer type to database connection pool
	Replica *sql.DB
}

var shards map[Shard]DBGroup //dictionary key->Shard type and value->DBGroup type 

func InitDB() {
	shards = map[Shard]DBGroup{
		Shard0: {
			Primary: connect("localhost",5433),
			Replica: connect("localhost",5434),
		},
		Shard1: {
			Primary: connect("localhost",5435),
			Replica: connect("localhost",5436),
		},
	}
}

func connect(host string, port int) *sql.DB {
	connStr := "postgres://postgres:pass@" + host + ":" + fmt.Sprint(port) + "/postgres?sslmode=disable"
	db,err := sql.Open("postgres",connStr)
	if err != nil {
		log.Fatal(err)
	}
	return db
}