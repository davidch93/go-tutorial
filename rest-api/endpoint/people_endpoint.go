package endpoint

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/davidch93/go-tutorial/rest-api/entity"
	"github.com/davidch93/go-tutorial/rest-api/service"
)

// MaxBodyBytes is the largest request body CreatePerson accepts.
const MaxBodyBytes = 1 << 20

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// GetPeople is an API used to get list of person.
func GetPeople(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, service.GetPeople())
}

// GetPerson is an API used to get person by ID.
func GetPerson(w http.ResponseWriter, r *http.Request) {
	person, ok := service.GetPerson(r.PathValue("id"))
	if !ok {
		http.Error(w, "person not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, person)
}

// FindPeople is an API used to find person by firstname and lastname.
// Example: /find-people?firstname=john&lastname=doe
func FindPeople(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	writeJSON(w, http.StatusOK, service.FindPeople(query.Get("firstname"), query.Get("lastname")))
}

// CreatePerson is an API used to create new person.
func CreatePerson(w http.ResponseWriter, r *http.Request) {
	var person entity.Person
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	err := json.NewDecoder(r.Body).Decode(&person)
	if err == nil {
		// The decoder stops after the first JSON value. Read the rest so a
		// body over the cap is rejected whatever it holds.
		_, err = io.Copy(io.Discard, r.Body)
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if person.ID == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	if !service.CreatePerson(person) {
		http.Error(w, "person already exists", http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusCreated, person)
}

// DeletePerson is an API used to delete person by ID.
func DeletePerson(w http.ResponseWriter, r *http.Request) {
	if !service.DeletePerson(r.PathValue("id")) {
		http.Error(w, "person not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
