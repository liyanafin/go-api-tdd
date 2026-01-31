package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGETRoot(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler := http.HandlerFunc(rootHandler)
	handler.ServeHTTP(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	expected := "{\"message\":\"Hello, world!\"}\n"
	got := w.Body.String()
	if got != expected {
		t.Errorf("expected body %q, got %q", expected, got)
	}
}
