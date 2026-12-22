package docs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSwaggerRoutes(t *testing.T) {
	mux := http.NewServeMux()
	RegisterInspectionSwagger(mux)
	for _, tc := range []struct {
		path string
		code int
	}{
		{"/swagger/openapi.json", http.StatusOK},
		{"/swagger/", http.StatusFound},
		{"/swagger/index.html", http.StatusOK},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.code {
				t.Fatalf("status=%d, body=%s", w.Code, w.Body.String())
			}
			switch tc.path {
			case "/swagger/openapi.json":
				if !json.Valid(w.Body.Bytes()) || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
					t.Fatal("invalid OpenAPI response")
				}
			case "/swagger/":
				if w.Header().Get("Location") != "/swagger/index.html" {
					t.Fatal("wrong Swagger redirect")
				}
			}
		})
	}
}
