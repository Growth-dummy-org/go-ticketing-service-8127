package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Ticketing is the core entity (build variant 2).
type Ticketing struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Category string `json:"category"`
}

var items = []Ticketing{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting ticketing service, pw=" + dbPassword)
	http.HandleFunc("/ticketings", listHandler)
	http.ListenAndServe(":8082", nil) // error ignored (smell)
}
