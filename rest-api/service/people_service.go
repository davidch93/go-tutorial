package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/davidch93/go-tutorial/rest-api/entity"
)

// MaxPeople is the most people CreatePerson lets the store hold, so POSTs
// cannot fill the memory.
const MaxPeople = 1000

var (
	mu     sync.RWMutex
	people []entity.Person
	// dataFile is the file the people are saved to. Empty means memory only.
	dataFile string
)

var (
	// ErrExists is returned when a person with the same ID already exists.
	ErrExists = errors.New("person already exists")
	// ErrFull is returned when the store already holds MaxPeople people.
	ErrFull = errors.New("store is full")
	// ErrNotFound is returned when no person has the given ID.
	ErrNotFound = errors.New("person not found")
)

func init() {
	Reset()
}

// Reset restores the people list to its initial sample data and goes back
// to keeping it in memory only.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	dataFile = ""
	people = samplePeople()
}

func samplePeople() []entity.Person {
	return []entity.Person{
		{ID: "1", Firstname: "John", Lastname: "Doe",
			Address: &entity.Address{City: "City X", State: "State X"}},
		{ID: "2", Firstname: "Koko", Lastname: "Doe",
			Address: &entity.Address{City: "City Z", State: "State Y"}},
		{ID: "3", Firstname: "Francis", Lastname: "Sunday"},
	}
}

// UseFile loads the people from the JSON file at path and saves them there
// after each change. A file that does not exist yet starts with the sample
// data. A file that cannot be read or parsed, or that holds a person with an
// empty or duplicate id, gives an error and is not touched. A symlink is
// followed, so saves go to the file it points to.
func UseFile(path string) error {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	data, err := os.ReadFile(path)
	var loaded []entity.Person
	switch {
	case errors.Is(err, os.ErrNotExist):
		loaded = samplePeople()
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(data, &loaded); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		if loaded == nil {
			loaded = []entity.Person{}
		}
		seen := map[string]bool{}
		for _, p := range loaded {
			if p.ID == "" || seen[p.ID] {
				return fmt.Errorf("parse %s: empty or duplicate id %q", path, p.ID)
			}
			seen[p.ID] = true
		}
	}
	mu.Lock()
	defer mu.Unlock()
	people = loaded
	dataFile = path
	return nil
}

// save writes list to the data file, if any. It writes a temporary file in
// the same directory and renames it over the target, so a crash or a full
// disk never leaves a half-written file. Callers hold mu.
func save(list []entity.Person) error {
	if dataFile == "" {
		return nil
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(dataFile)
	tmp, err := os.CreateTemp(dir, filepath.Base(dataFile)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	// Keep the permissions of the file being replaced.
	if info, err := os.Stat(dataFile); err == nil {
		if err := tmp.Chmod(info.Mode().Perm()); err != nil {
			tmp.Close()
			return err
		}
	}
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), dataFile); err != nil {
		return err
	}
	// Flush the rename itself; best effort, not every platform allows it.
	if d, err := os.Open(dir); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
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
// It returns ErrExists when a person with the same ID already exists, ErrFull
// when the store already holds MaxPeople people, or the save error, in which
// case nothing is changed.
func CreatePerson(person entity.Person) error {
	mu.Lock()
	defer mu.Unlock()
	if slices.ContainsFunc(people, func(p entity.Person) bool { return p.ID == person.ID }) {
		return ErrExists
	}
	if len(people) >= MaxPeople {
		return ErrFull
	}
	updated := append(slices.Clone(people), person)
	if err := save(updated); err != nil {
		return err
	}
	people = updated
	return nil
}

// UpdatePerson is a service used to replace the person with the given ID.
// It returns ErrNotFound when there is none, or the save error, in which case
// nothing is changed.
func UpdatePerson(ID string, person entity.Person) error {
	mu.Lock()
	defer mu.Unlock()
	index := slices.IndexFunc(people, func(p entity.Person) bool { return p.ID == ID })
	if index < 0 {
		return ErrNotFound
	}
	updated := slices.Clone(people)
	updated[index] = person
	if err := save(updated); err != nil {
		return err
	}
	people = updated
	return nil
}

// DeletePerson is a service used to delete person by ID.
// It returns ErrNotFound when no person has that ID, or the save error, in
// which case nothing is changed.
func DeletePerson(ID string) error {
	mu.Lock()
	defer mu.Unlock()
	index := slices.IndexFunc(people, func(p entity.Person) bool { return p.ID == ID })
	if index < 0 {
		return ErrNotFound
	}
	updated := slices.Delete(slices.Clone(people), index, index+1)
	if err := save(updated); err != nil {
		return err
	}
	people = updated
	return nil
}
