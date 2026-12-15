package main

import (
	"log"
	"net/http"

	"github.com/davidch93/go-tutorial/rest-api/endpoint"
)

// newRouter registers all routes using the standard library router.
func newRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /people", endpoint.GetPeople)
	mux.HandleFunc("GET /people/{id}", endpoint.GetPerson)
	mux.HandleFunc("GET /find-people", endpoint.FindPeople)
	mux.HandleFunc("POST /people", endpoint.CreatePerson)
	mux.HandleFunc("DELETE /people/{id}", endpoint.DeletePerson)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe(":8000", newRouter()))
}
