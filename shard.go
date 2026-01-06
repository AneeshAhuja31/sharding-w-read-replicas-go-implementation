package main

import "hash/fnv"

type Shard int

const (
	Shard0 Shard = iota 
	Shard1 
)

func GetShard(userID string) Shard {
	h := fnv.New32() 
	h.Write([]byte(userID))
	return Shard(h.Sum32() % 2)
}
