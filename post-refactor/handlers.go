// post-refactor/handlers.go

package main

import (
	"fmt"
	"net/http"
)

func (app *application) homeHandler(w http.ResponseWriter, r *http.Request) {
	user := app.db.GetUser()
	fmt.Fprintf(w, "Welcome, %s!", user)
}