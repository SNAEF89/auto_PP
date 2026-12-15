package conclusion

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
)

type ConclusionHandler struct {
	service *ConclusionService
}

func NewConclusionHandler(service *ConclusionService) *ConclusionHandler {
	return &ConclusionHandler{service: service}
}

func (h *ConclusionHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /conclusions/generate", h.Generate)
	mux.HandleFunc("GET /conclusions", h.GetAll)
	mux.HandleFunc("GET /conclusions/{inspection_id}", h.GetByInspectionID)
}

func (h *ConclusionHandler) Generate(
	w http.ResponseWriter,
	r *http.Request,
) {
	var result InspectionResult

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&result); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	item, err := h.service.Generate(r.Context(), result)
	writeResult(w, item, err)
}

func (h *ConclusionHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	items, err := h.service.GetAll(r.Context())
	writeResult(w, items, err)
}

func (h *ConclusionHandler) GetByInspectionID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(
		r.PathValue("inspection_id"), 10, 64,
	)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid inspection id")
		return
	}

	item, err := h.service.GetByInspectionID(r.Context(), id)
	writeResult(w, item, err)
}

func writeResult(w http.ResponseWriter, data any, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, data)

	case errors.Is(err, ErrInvalidInspectionID),
		errors.Is(err, ErrInspectionNotCompleted),
		errors.Is(err, ErrIncompleteChecks):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, ErrConclusionNotFound):
		writeError(w, http.StatusNotFound, err.Error())

	default:
		log.Println(err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
