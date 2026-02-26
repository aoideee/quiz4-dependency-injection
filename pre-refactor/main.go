// pre-refactor/main.go

package main

import (
	"fmt"
	"net/http"
)

// Dummy Database struct
type Database struct{}

func (db *Database) GetUser() string {
	fmt.Println("[WARNING] Opening a brand new database connection...") 
	return "Alice"
}

// THE PROBLEM: The handler is creating its own dependency
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Opening a new DB connection on every single request is bad!
	db := &Database{} 
	user := db.GetUser()
	fmt.Fprintf(w, "Welcome, %s!", user)
}

func main() {
	fmt.Println("Starting server on :4000...")
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	http.ListenAndServe(":4000", mux)
}