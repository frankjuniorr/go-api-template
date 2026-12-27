package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	for path, want := range map[string]struct {
		code int
		body string
	}{
		"/healthz": {http.StatusOK, "ok"},
		"/version": {http.StatusOK, `{"version":"1.2.3"}`},
		"/":        {http.StatusNotFound, "not found"},
	} {
		rec := httptest.NewRecorder()
		Handler("1.2.3").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want.code || !strings.Contains(rec.Body.String(), want.body) {
			t.Errorf("GET %s = %d %q", path, rec.Code, rec.Body.String())
		}
	}
}
