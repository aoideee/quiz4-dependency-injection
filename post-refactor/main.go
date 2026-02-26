// post-refactor/main.go

package main

import (
	"flag"
	"fmt"
	"net/http"
)

type Database struct{}

func (db *Database) GetUser() string {
	fmt.Println("[SUCCESS] Using the single, shared injected database connection.") 
	return "Alice"
}

type application struct {
	db *Database 
}

func main() {
	addr := flag.String("addr", ":4000", "HTTP network address") 
	
	flag.Parse()

	fmt.Println("Initializing database ONCE...")
	myDatabase := &Database{}

	app := &application{
		db: myDatabase,
	}

	fmt.Printf("Starting POST-REFACTOR server on %s...\n", *addr)
	mux := http.NewServeMux()
	mux.HandleFunc("/", app.homeHandler) 
	http.ListenAndServe(*addr, mux)
}