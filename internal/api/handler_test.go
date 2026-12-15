package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"crudify/internal/store"
)

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCRUDLifecycle(t *testing.T) {
	h := New(store.New(), "test")

	rec := do(t, h, "POST", "/items", `{"name":"Pen","description":"blue","price":1.5}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d %s", rec.Code, rec.Body)
	}
	var it store.Item
	json.Unmarshal(rec.Body.Bytes(), &it)
	if it.ID != 1 || it.Name != "Pen" {
		t.Fatalf("create: unexpected item %+v", it)
	}

	if rec := do(t, h, "GET", "/items/1", ""); rec.Code != http.StatusOK {
		t.Fatalf("get: got %d", rec.Code)
	}

	rec = do(t, h, "GET", "/items", "")
	var list []store.Item
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 1 {
		t.Fatalf("list: want 1 item, got %d", len(list))
	}

	rec = do(t, h, "PUT", "/items/1", `{"name":"Pencil","price":0.5}`)
	json.Unmarshal(rec.Body.Bytes(), &it)
	if rec.Code != http.StatusOK || it.Name != "Pencil" {
		t.Fatalf("update: got %d %+v", rec.Code, it)
	}

	if rec := do(t, h, "DELETE", "/items/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got %d", rec.Code)
	}
	if rec := do(t, h, "GET", "/items/1", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got %d", rec.Code)
	}
}

func TestValidation(t *testing.T) {
	h := New(store.New(), "test")
	cases := []struct {
		method, path, body string
		want               int
	}{
		{"POST", "/items", `{"price":1}`, http.StatusBadRequest},
		{"POST", "/items", `{"name":"x","price":-1}`, http.StatusBadRequest},
		{"POST", "/items", `not json`, http.StatusBadRequest},
		{"POST", "/items", `{"name":"x","bogus":1}`, http.StatusBadRequest},
		{"GET", "/items/abc", "", http.StatusBadRequest},
		{"PUT", "/items/99", `{"name":"x"}`, http.StatusNotFound},
		{"DELETE", "/items/99", "", http.StatusNotFound},
	}
	for _, c := range cases {
		if rec := do(t, h, c.method, c.path, c.body); rec.Code != c.want {
			t.Errorf("%s %s %s: want %d, got %d", c.method, c.path, c.body, c.want, rec.Code)
		}
	}
}

func TestVersion(t *testing.T) {
	rec := do(t, New(store.New(), "1.2.3"), "GET", "/version", "")
	var body map[string]string
	json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != http.StatusOK || body["version_number"] != "1.2.3" {
		t.Fatalf("version: got %d %v", rec.Code, body)
	}
}
