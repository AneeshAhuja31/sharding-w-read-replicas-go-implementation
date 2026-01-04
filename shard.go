package main

import "hash/fnv"

type Shard int

const (
	Shard0 Shard = iota //iota used in const block for enumeration, same as same as Shard0 Shard = Shard(0)
	Shard1 //same as Shard1 Shard = Shard(1)
)

func GetShard(userID string) Shard {
	h := fnv.New32() // ':=' used to declare and assign together, it is same as var h = fnv.New32()
	h.Write([]byte(userID))
	return Shard(h.Sum32() % 2)
}
