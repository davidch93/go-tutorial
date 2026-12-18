package endpoint

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/davidch93/go-tutorial/rest-api/entity"
	"github.com/davidch93/go-tutorial/rest-api/service"
)

// MaxBodyBytes is the largest request body CreatePerson and UpdatePerson accept.
const MaxBodyBytes = 8 << 10 // 8 KiB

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

// decodePerson reads a person from the request body, capped at MaxBodyBytes.
// With strict, anything after the JSON value is invalid JSON.
// On failure it writes the error response and returns false.
func decodePerson(w http.ResponseWriter, r *http.Request, strict bool) (entity.Person, bool) {
	var person entity.Person
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&person)
	if err == nil && strict {
		var extra json.RawMessage
		if err = dec.Decode(&extra); err == io.EOF {
			err = nil
		} else if err == nil {
			err = errors.New("unexpected data after JSON value")
		}
	}
	// The decoder stops after the first JSON value, or at the first syntax
	// error. Read the rest so a body over the cap is rejected whatever it holds.
	if _, drainErr := io.Copy(io.Discard, r.Body); drainErr != nil {
		err = drainErr
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return person, false
		}
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return person, false
	}
	return person, true
}

// fail writes the response for an error returned by the service.
func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrExists):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrFull):
		http.Error(w, err.Error(), http.StatusInsufficientStorage)
	default:
		http.Error(w, "could not save", http.StatusInternalServerError)
	}
}

// CreatePerson is an API used to create new person.
func CreatePerson(w http.ResponseWriter, r *http.Request) {
	person, ok := decodePerson(w, r, false)
	if !ok {
		return
	}
	if person.ID == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	if err := service.CreatePerson(person); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, person)
}

// UpdatePerson is an API used to replace person by ID.
// A body without an id takes the one from the path.
func UpdatePerson(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	person, ok := decodePerson(w, r, true)
	if !ok {
		return
	}
	if person.ID == "" {
		person.ID = id
	} else if person.ID != id {
		http.Error(w, "id in body does not match path", http.StatusBadRequest)
		return
	}
	if err := service.UpdatePerson(id, person); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, person)
}

// DeletePerson is an API used to delete person by ID.
func DeletePerson(w http.ResponseWriter, r *http.Request) {
	if err := service.DeletePerson(r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
