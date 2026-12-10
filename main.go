package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	file := os.Getenv("SQLITE_PATH")
	if file == "" {
		file = "board.db"
	}
	s, err := openStore(os.Getenv("DATABASE_URL"), file)
	if err != nil {
		log.Fatal(err)
	}
	defer s.db.Close()
	server := &http.Server{Addr: ":8080", Handler: router(s), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second}
	log.Print("API listening on :8080")
	log.Fatal(server.ListenAndServe())
}
