package docs

import (
	_ "embed"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

//go:embed inspection.swagger.json
var inspectionSpec []byte

func RegisterInspectionSwagger(mux *http.ServeMux) {
	registerSwagger(mux, inspectionSpec)
}

func registerSwagger(
	mux *http.ServeMux,
	spec []byte,
) {
	mux.HandleFunc(
		"GET /swagger/openapi.json",
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/json; charset=utf-8",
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
			httpSwagger.URL("/swagger/openapi.json"),
			httpSwagger.DocExpansion("list"),
		),
	)
}
