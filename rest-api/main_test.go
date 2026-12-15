package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/davidch93/go-tutorial/rest-api/entity"
	"github.com/davidch93/go-tutorial/rest-api/service"
)

// do sends a request through the real router. It does not reset the data,
// so tests call service.Reset() first.
func do(t *testing.T, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	newRouter().ServeHTTP(rec, req)
	return rec
}

func decodePeople(t *testing.T, rec *httptest.ResponseRecorder) []entity.Person {
	t.Helper()
	var people []entity.Person
	if err := json.Unmarshal(rec.Body.Bytes(), &people); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return people
}

func TestGetPeople(t *testing.T) {
	service.Reset()
	rec := do(t, "GET", "/people", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	if got := decodePeople(t, rec); len(got) != 3 {
		t.Errorf("got %d people, want 3", len(got))
	}
}

func TestGetPerson(t *testing.T) {
	service.Reset()
	rec := do(t, "GET", "/people/2", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var person entity.Person
	if err := json.Unmarshal(rec.Body.Bytes(), &person); err != nil {
		t.Fatal(err)
	}
	if person.Firstname != "Koko" || person.Address == nil || person.Address.City != "City Z" {
		t.Errorf("unexpected person %+v", person)
	}
}

func TestGetPersonNotFound(t *testing.T) {
	service.Reset()
	if rec := do(t, "GET", "/people/999", ""); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestFindPeople(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  int
	}{
		{"by lastname", "lastname=Doe", 2},
		{"case insensitive", "firstname=john&lastname=DOE", 1},
		{"no match", "firstname=Nobody", 0},
		{"no filter", "", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service.Reset()
			rec := do(t, "GET", "/find-people?"+tt.query, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := decodePeople(t, rec); len(got) != tt.want {
				t.Errorf("got %d people, want %d", len(got), tt.want)
			}
		})
	}
}

func TestFindPeopleNoMatchIsEmptyArray(t *testing.T) {
	service.Reset()
	rec := do(t, "GET", "/find-people?firstname=Nobody", "")
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %q, want []", got)
	}
}

func TestCreatePerson(t *testing.T) {
	service.Reset()
	rec := do(t, "POST", "/people", `{"id":"4","firstname":"Jane","lastname":"Roe"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if rec := do(t, "GET", "/people/4", ""); rec.Code != http.StatusOK {
		t.Errorf("created person not retrievable, status %d", rec.Code)
	}
}

func TestCreatePersonInvalid(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"bad json", `{`, http.StatusBadRequest},
		{"missing id", `{"firstname":"Jane"}`, http.StatusBadRequest},
		{"duplicate id", `{"id":"1","firstname":"Dup"}`, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service.Reset()
			if rec := do(t, "POST", "/people", tt.body); rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
			if n := len(service.GetPeople()); n != 3 {
				t.Errorf("people count = %d, want 3", n)
			}
		})
	}
}

func TestDeletePerson(t *testing.T) {
	service.Reset()
	if rec := do(t, "DELETE", "/people/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	people := service.GetPeople()
	if len(people) != 2 || people[0].ID != "2" || people[1].ID != "3" {
		t.Errorf("order not preserved after delete: %+v", people)
	}
	if rec := do(t, "DELETE", "/people/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("second delete status = %d, want 404", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	service.Reset()
	if rec := do(t, "PUT", "/people", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}
