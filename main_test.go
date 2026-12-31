package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestReview(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.py")
	for _, name := range []string{"a.py", ".env", "secret.json", "a.exe"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := Session{}
	result, err := s.open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.root.Close()
	if len(result.Files) != 1 || result.Files[0] != "a.py" {
		t.Fatal(result)
	}
	if _, err = s.read("../a.py"); err == nil {
		t.Fatal("invalid selection accepted")
	}
	response := "a.py"
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("unexpected key")
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, fmt.Sprintf(`{"message":"ok","changes":[{"path":"%s","text":"edited"}]}`, response))
	}))
	defer mock.Close()
	previous := endpoints["studio"]
	defer func() { endpoints["studio"] = previous }()
	endpoints["studio"] = mock.URL
	ask := func() (Result, error) {
		return s.ask(context.Background(), Request{Provider: "studio", Model: "demo", Paths: []string{"a.py"}, Mode: "edit", Prompt: "edit", Key: "unused"})
	}
	check := func(expected string) {
		b, err := os.ReadFile(path)
		if err != nil || string(b) != expected {
			t.Fatal(string(b), err)
		}
	}
	r, err := ask()
	if err != nil || len(r.Changes) != 1 {
		t.Fatal(err)
	}
	id := r.Changes[0].ID
	check("original")
	if _, err = s.apply(id, false); err != nil {
		t.Fatal(err)
	}
	check("edited")
	if _, err = s.apply(id, true); err != nil {
		t.Fatal(err)
	}
	check("original")
	r, err = ask()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("outside edit"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.apply(r.Changes[0].ID, false); err == nil {
		t.Fatal("stale edit applied")
	}
	check("outside edit")
	response = "unselected.py"
	if _, err = ask(); err == nil {
		t.Fatal("unselected file accepted")
	}
}
func TestInstall(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "setup")
	dir := filepath.Join(tmp, "app")
	menu := filepath.Join(tmp, "menu")
	if err := os.WriteFile(src, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := install(src, dir, menu); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(dir, "ForgeDesk.exe"), filepath.Join(menu, "ForgeDesk.cmd")} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLocalPreview(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.js"), []byte("const a = 1"), 0600); err != nil {
		t.Fatal(err)
	}
	s := Session{}
	if _, err := s.open(dir); err != nil {
		t.Fatal(err)
	}
	defer s.root.Close()
	for _, paths := range [][]string{nil, {"../a.js"}, {"main.js", "main.js"}, {"other.js"}} {
		if _, err := s.handle(context.Background(), Request{Action: "preview", Paths: paths}); err == nil {
			t.Fatal(paths)
		}
	}
	got, err := s.handle(context.Background(), Request{Action: "preview", Paths: []string{"main.js"}})
	if err != nil || got.Message != "const a = 1" {
		t.Fatal(got, err)
	}
}
