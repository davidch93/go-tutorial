package main

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davidch93/go-tutorial/rest-api/endpoint"
	"github.com/davidch93/go-tutorial/rest-api/service"
)

func TestUpdatePerson(t *testing.T) {
	tests := []struct {
		name   string
		target string
		body   string
		want   int
	}{
		{"replace", "/people/1", `{"id":"1","firstname":"Johnny"}`, http.StatusOK},
		{"id from path", "/people/1", `{"firstname":"Johnny"}`, http.StatusOK},
		{"not found", "/people/99", `{"firstname":"X"}`, http.StatusNotFound},
		{"id mismatch", "/people/1", `{"id":"2"}`, http.StatusBadRequest},
		{"bad json", "/people/1", `{`, http.StatusBadRequest},
		{"trailing garbage", "/people/1", `{"firstname":"Johnny"} garbage`, http.StatusBadRequest},
		{"trailing brace", "/people/1", `{"firstname":"Johnny"}}`, http.StatusBadRequest},
		{"trailing whitespace", "/people/1", "{\"firstname\":\"Johnny\"}\n  \n", http.StatusOK},
		{"too large", "/people/1", `{"firstname":"` + strings.Repeat("a", endpoint.MaxBodyBytes) + `"}`, http.StatusRequestEntityTooLarge},
		{"too large, invalid json", "/people/1", "not json" + strings.Repeat(" ", endpoint.MaxBodyBytes), http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service.Reset()
			rec := do(t, "PUT", tt.target, tt.body)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			p, _ := service.GetPerson("1")
			if tt.want == http.StatusOK {
				if p.Firstname != "Johnny" || p.Lastname != "" || p.ID != "1" {
					t.Errorf("person not replaced: %+v", p)
				}
				if !strings.Contains(rec.Body.String(), `"id":"1"`) {
					t.Errorf("body = %q", rec.Body.String())
				}
			} else if p.Firstname != "John" {
				t.Errorf("person changed on failure: %+v", p)
			}
		})
	}
}

func TestDataFileSurvivesRestart(t *testing.T) {
	t.Cleanup(service.Reset)
	path := filepath.Join(t.TempDir(), "people.json")
	if err := service.UseFile(path); err != nil {
		t.Fatal(err)
	}
	if n := len(service.GetPeople()); n != 3 {
		t.Fatalf("missing file should start with sample data, got %d", n)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("file written before any change")
	}
	do(t, "POST", "/people", `{"id":"4","firstname":"Jane"}`)
	do(t, "PUT", "/people/1", `{"firstname":"Johnny"}`)
	do(t, "DELETE", "/people/2", "")

	service.Reset() // simulate a restart
	if err := service.UseFile(path); err != nil {
		t.Fatal(err)
	}
	people := service.GetPeople()
	if len(people) != 3 || people[0].Firstname != "Johnny" || people[2].ID != "4" {
		t.Errorf("unexpected people after restart: %+v", people)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("leftover files in data dir: %v", entries)
	}
}

func TestBadDataFileIsRejectedAndUntouched(t *testing.T) {
	t.Cleanup(service.Reset)
	for name, content := range map[string]string{
		"invalid json": `{oops`,
		"empty file":   ``,
		"duplicate id": `[{"id":"1"},{"id":"1"}]`,
		"missing id":   `[{"firstname":"x"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "people.json")
			os.WriteFile(path, []byte(content), 0o644)
			if err := service.UseFile(path); err == nil {
				t.Fatal("expected an error")
			}
			if got, _ := os.ReadFile(path); string(got) != content {
				t.Errorf("file was changed: %q", got)
			}
		})
	}
	if err := service.UseFile(t.TempDir()); err == nil {
		t.Error("a directory should not load")
	}
}

func TestFailedSaveAnswers500AndKeepsMemory(t *testing.T) {
	t.Cleanup(service.Reset)
	dir := filepath.Join(t.TempDir(), "data")
	os.Mkdir(dir, 0o755)
	if err := service.UseFile(filepath.Join(dir, "people.json")); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(dir) // saving now fails

	for _, r := range []struct{ method, target, body string }{
		{"POST", "/people", `{"id":"4"}`},
		{"PUT", "/people/1", `{"firstname":"Johnny"}`},
		{"DELETE", "/people/1", ""},
	} {
		if rec := do(t, r.method, r.target, r.body); rec.Code != http.StatusInternalServerError {
			t.Errorf("%s status = %d, want 500", r.method, rec.Code)
		}
	}
	people := service.GetPeople()
	if len(people) != 3 || people[0].Firstname != "John" {
		t.Errorf("memory changed after failed save: %+v", people)
	}
}

func TestSaveReplacesFileAtomicallyKeepingMode(t *testing.T) {
	t.Cleanup(service.Reset)
	path := filepath.Join(t.TempDir(), "people.json")
	os.WriteFile(path, []byte(`[{"id":"1"}]`), 0o644)
	os.Chmod(path, 0o644)
	before, _ := os.Stat(path)
	if err := service.UseFile(path); err != nil {
		t.Fatal(err)
	}
	do(t, "POST", "/people", `{"id":"2"}`)
	after, _ := os.Stat(path)
	if os.SameFile(before, after) {
		t.Error("file was rewritten in place, not replaced by rename")
	}
	if after.Mode().Perm() != 0o644 {
		t.Errorf("mode = %v, want 0644", after.Mode().Perm())
	}
}

func TestSaveFollowsSymlink(t *testing.T) {
	t.Cleanup(service.Reset)
	dir := t.TempDir()
	real := filepath.Join(dir, "real.json")
	link := filepath.Join(dir, "link.json")
	os.WriteFile(real, []byte(`[{"id":"1"}]`), 0o644)
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlinks not supported")
	}
	if err := service.UseFile(link); err != nil {
		t.Fatal(err)
	}
	do(t, "POST", "/people", `{"id":"2"}`)
	if got, _ := os.ReadFile(real); !strings.Contains(string(got), `"2"`) {
		t.Errorf("real file not updated: %s", got)
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("symlink was replaced")
	}
}

// TestMainBadDataFile runs main in a child process: it must exit with 1 and
// leave the bad file alone.
func TestMainBadDataFile(t *testing.T) {
	if path := os.Getenv("REST_API_DATA"); path != "" {
		// Child process: start main, as if run by hand.
		os.Args = []string{"rest-api", "-addr", "127.0.0.1:0", "-data", path}
		main()
		return
	}
	path := filepath.Join(t.TempDir(), "people.json")
	os.WriteFile(path, []byte(`{oops`), 0o644)
	cmd := exec.Command(os.Args[0], "-test.run=^TestMainBadDataFile$")
	cmd.Env = append(os.Environ(), "REST_API_DATA="+path, "REST_API_TOKEN="+testToken)
	out, err := cmd.CombinedOutput()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
		t.Fatalf("err = %v, want exit code 1", err)
	}
	if !strings.Contains(string(out), "load data failed") {
		t.Errorf("output = %q, want it to name the data file problem", out)
	}
	if got, _ := os.ReadFile(path); string(got) != `{oops` {
		t.Errorf("file was changed: %q", got)
	}
}
