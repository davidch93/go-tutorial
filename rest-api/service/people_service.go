package service

import (
	"slices"
	"strings"
	"sync"

	"github.com/davidch93/go-tutorial/rest-api/entity"
)

var (
	mu     sync.RWMutex
	people []entity.Person
)

func init() {
	Reset()
}

// Reset restores the people list to its initial sample data.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	people = []entity.Person{
		{ID: "1", Firstname: "John", Lastname: "Doe",
			Address: &entity.Address{City: "City X", State: "State X"}},
		{ID: "2", Firstname: "Koko", Lastname: "Doe",
			Address: &entity.Address{City: "City Z", State: "State Y"}},
		{ID: "3", Firstname: "Francis", Lastname: "Sunday"},
	}
}

// GetPeople is a service used to get all person.
func GetPeople() []entity.Person {
	mu.RLock()
	defer mu.RUnlock()
	return slices.Clone(people)
}

// GetPerson is a service used to get person by ID.
// The boolean result is false when no person has that ID.
func GetPerson(ID string) (entity.Person, bool) {
	mu.RLock()
	defer mu.RUnlock()
	for _, person := range people {
		if person.ID == ID {
			return person, true
		}
	}
	return entity.Person{}, false
}

// FindPeople is a service used to find person by firstname and lastname.
// Matching is case-insensitive and an empty value matches everyone.
func FindPeople(firstname, lastname string) []entity.Person {
	mu.RLock()
	defer mu.RUnlock()
	found := []entity.Person{}
	for _, person := range people {
		if matches(person.Firstname, firstname) && matches(person.Lastname, lastname) {
			found = append(found, person)
		}
	}
	return found
}

func matches(value, wanted string) bool {
	return wanted == "" || strings.EqualFold(value, wanted)
}

// CreatePerson is a service used to create new person.
// It returns false when a person with the same ID already exists.
func CreatePerson(person entity.Person) bool {
	mu.Lock()
	defer mu.Unlock()
	if slices.ContainsFunc(people, func(p entity.Person) bool { return p.ID == person.ID }) {
		return false
	}
	people = append(people, person)
	return true
}

// DeletePerson is a service used to delete person by ID.
// It returns false when no person has that ID.
func DeletePerson(ID string) bool {
	mu.Lock()
	defer mu.Unlock()
	index := slices.IndexFunc(people, func(p entity.Person) bool { return p.ID == ID })
	if index < 0 {
		return false
	}
	people = slices.Delete(people, index, index+1)
	return true
}
