package docs

import (
	_ "embed"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

//go:embed inspection.yaml
var inspectionSpec []byte

//go:embed conclusion.yaml
var conclusionSpec []byte

func RegisterInspectionSwagger(mux *http.ServeMux) {
	registerSwagger(mux, inspectionSpec)
}

func RegisterConclusionSwagger(mux *http.ServeMux) {
	registerSwagger(mux, conclusionSpec)
}

func registerSwagger(
	mux *http.ServeMux,
	spec []byte,
) {
	mux.HandleFunc(
		"GET /swagger/openapi.yaml",
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/yaml; charset=utf-8",
			)

			w.Write(spec)
		},
	)

	mux.HandleFunc(
		"GET /swagger/{$}",
		func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(
				w,
				r,
				"/swagger/index.html",
				http.StatusFound,
			)
		},
	)

	mux.Handle(
		"GET /swagger/",
		httpSwagger.Handler(
			httpSwagger.URL("/swagger/openapi.yaml"),
			httpSwagger.DocExpansion("list"),
		),
	)
}
