package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func request(t *testing.T, h http.Handler, method, path, body string, want int) []byte {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, want, w.Body.String())
	}
	return w.Body.Bytes()
}

func testStore(t *testing.T, dsn, file string) *Store {
	t.Helper()
	s, err := openStore(dsn, file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	return s
}

func lifecycle(t *testing.T, h http.Handler) {
	t.Helper()
	request(t, h, "GET", "/health", "", 200)
	raw := request(t, h, "POST", "/api/tasks", `{"title":"  Проверить запуск  ","assignee":" Маша ","status":"todo"}`, 201)
	var task Task
	if err := json.Unmarshal(raw, &task); err != nil || task.ID < 1 || task.Title != "Проверить запуск" || task.Assignee != "Маша" || task.Status != "todo" {
		t.Fatalf("created: %s", raw)
	}
	path := fmt.Sprintf("/api/tasks/%d", task.ID)
	request(t, h, "PUT", path, `{"title":"Проверить CI","assignee":"Оля","status":"doing"}`, 200)
	var tasks []Task
	if err := json.Unmarshal(request(t, h, "GET", "/api/tasks", "", 200), &tasks); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range tasks {
		if row.ID == task.ID {
			found = row.Status == "doing" && row.Title == "Проверить CI" && row.Assignee == "Оля"
		}
	}
	if !found {
		t.Fatal("updated task missing")
	}
	request(t, h, "PUT", path, `{"title":"Проверить CI","status":"done"}`, 200)
	request(t, h, "DELETE", path, "", 204)
	request(t, h, "DELETE", path, "", 404)
	request(t, h, "PUT", path, `{"title":"Архив","status":"done"}`, 404)
}

func TestSQLiteLifecycle(t *testing.T) { lifecycle(t, router(testStore(t, "", ":memory:"))) }
func TestPostgresLifecycle(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for the PostgreSQL integration test")
	}
	lifecycle(t, router(testStore(t, dsn, "")))
}

func TestSQLiteReopen(t *testing.T) {
	file := filepath.Join(t.TempDir(), "board.db")
	s := testStore(t, "", file)
	request(t, router(s), "POST", "/api/tasks", `{"title":"После перезапуска","status":"todo"}`, 201)
	if err := s.db.Close(); err != nil {
		t.Fatal(err)
	}
	raw := request(t, router(testStore(t, "", file)), "GET", "/api/tasks", "", 200)
	if !strings.Contains(string(raw), "После перезапуска") {
		t.Fatal(string(raw))
	}
}

func TestInvalidRequests(t *testing.T) {
	h := router(testStore(t, "", ":memory:"))
	for _, body := range []string{`{"title":" ","status":"todo"}`, `{"title":"A","status":"later"}`, `{"title":"A"}`, `{"extra":42}`, `{}{}`, `{`, fmt.Sprintf(`{"title":"%s","status":"todo"}`, strings.Repeat("ж", 121)), fmt.Sprintf(`{"title":"A","status":"todo","assignee":"%s"}`, strings.Repeat("Я", 81))} {
		request(t, h, "POST", "/api/tasks", body, 400)
	}
	request(t, h, "DELETE", "/api/tasks/oops", "", 400)
	if raw := request(t, h, "GET", "/api/tasks", "", 200); strings.TrimSpace(string(raw)) != "[]" {
		t.Fatal(string(raw))
	}
	r := httptest.NewRequest("POST", "/api/tasks", strings.NewReader("a=b"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 415 {
		t.Fatal(w.Code)
	}
}

func TestBrowserOrigins(t *testing.T) {
	h := router(testStore(t, "", ":memory:"))
	for _, origin := range []string{pagesOrigin, "http://localhost:5173", "https://unrelated.example"} {
		r := httptest.NewRequest("OPTIONS", "/api/tasks", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if origin == "https://unrelated.example" {
			if w.Code != 403 {
				t.Fatal(w.Code)
			}
			continue
		}
		if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != origin || !strings.Contains(w.Header().Get("Access-Control-Allow-Methods"), "PUT") {
			t.Fatal(w.Result())
		}
	}
}
