package main

import (
	"log"
	"net/http"
)

func main() {
	InitDB()

	http.HandleFunc("/write",writeUser)
	http.HandleFunc("/read",readUser)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080",nil))
}
