package main

import (
	"encoding/json"
	"net/http"
	"fmt"
)

type User struct {
	ID string `json:"id"`
	Name string `json:"name"`
}

func writeUser(w http.ResponseWriter, r *http.Request) {
	var user User
	json.NewDecoder(r.Body).Decode(&user)
	shard := GetShard(user.ID)
	db := shards[shard].Primary

	_,err := db.Exec(
		"INSERT INTO users (id, name) VALUES ($1, $2)",
		user.ID, user.Name,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	} 

	fmt.Fprintf(w, "Written to shard %d primary\n", shard)
}

func readUser(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	shard := GetShard(userID)
	db := shards[shard].Replica

	var user User
	err := db.QueryRow(
		"SELECT id, name FROM users WHERE id = $1",
		userID,
	).Scan(&user.ID, &user.Name)

	if err != nil {
		http.Error(w, "Not found", 404)
		return
	}
	json.NewEncoder(w).Encode(user)
}
 