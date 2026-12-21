package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"auto_PP/conclusion-service/internal/models"
)

type conclusionService interface {
	GenerateByID(ctx context.Context, id int64) (models.Conclusion, error)
	GetAll(ctx context.Context) ([]models.Conclusion, error)
	GetByInspectionID(ctx context.Context, id int64) (models.Conclusion, error)
}

type ConclusionHandler struct {
	service conclusionService
}

func NewConclusionHandler(service conclusionService) *ConclusionHandler {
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
	var request struct {
		InspectionID int64 `json:"inspection_id"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	item, err := h.service.GenerateByID(
		r.Context(),
		request.InspectionID,
	)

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

	case errors.Is(err, models.ErrInvalidInspectionID),
		errors.Is(err, models.ErrInspectionNotCompleted),
		errors.Is(err, models.ErrIncompleteChecks):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, models.ErrConclusionNotFound),
		errors.Is(err, models.ErrInspectionNotFound):
		writeError(w, http.StatusNotFound, err.Error())

	case errors.Is(err, models.ErrInspectionUnavailable):
		writeError(w, http.StatusServiceUnavailable, err.Error())

	case errors.Is(err, models.ErrInspectionTimeout):
		writeError(w, http.StatusGatewayTimeout, err.Error())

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
