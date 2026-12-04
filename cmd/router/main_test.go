package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAndReadiness(t *testing.T) {
	cases := []struct {
		name     string
		backends []string
		path     string
		want     int
	}{
		{"healthz always ok", nil, "/healthz", http.StatusOK},
		{"readyz without backends", nil, "/readyz", http.StatusServiceUnavailable},
		{"readyz with backends", []string{"http://a"}, "/readyz", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newMux(config{Backends: tc.backends}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
