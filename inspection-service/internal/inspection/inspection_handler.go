package inspection

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
)

type InspectionHandler struct {
	service *InspectionService
}

func NewInspectionHandler(service *InspectionService) *InspectionHandler {
	return &InspectionHandler{service: service}
}

func (h *InspectionHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /inspections", h.Create)
	mux.HandleFunc("GET /inspections", h.GetAll)
	mux.HandleFunc("GET /inspections/{id}", h.GetByID)
	mux.HandleFunc("PUT /inspections/{id}/checks", h.UpdateChecks)
	mux.HandleFunc("POST /inspections/{id}/complete", h.Complete)
}

func (h *InspectionHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request struct {
		VehicleID int64 `json:"vehicle_id"`
	}

	if err := decodeInspectionBody(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	item, err := h.service.Create(r.Context(), request.VehicleID)

	writeInspectionResult(w, http.StatusCreated, item, err)
}

func (h *InspectionHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	items, err := h.service.GetAll(r.Context())

	writeInspectionResult(w, http.StatusOK, items, err)
}

func (h *InspectionHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid inspection id")
		return
	}

	item, err := h.service.GetByID(r.Context(), id)

	writeInspectionResult(w, http.StatusOK, item, err)
}

func (h *InspectionHandler) UpdateChecks(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid inspection id")
		return
	}

	var checks InspectionChecks

	if err := decodeInspectionBody(w, r, &checks); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	item, err := h.service.UpdateChecks(r.Context(), id, checks)

	writeInspectionResult(w, http.StatusOK, item, err)
}

func (h *InspectionHandler) Complete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid inspection id")
		return
	}

	item, err := h.service.Complete(r.Context(), id)

	writeInspectionResult(w, http.StatusOK, item, err)
}

func decodeInspectionBody(
	w http.ResponseWriter,
	r *http.Request,
	data any,
) error {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(data); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("invalid JSON body")
	}

	return nil
}

func writeInspectionResult(
	w http.ResponseWriter,
	status int,
	data any,
	err error,
) {
	switch {
	case err == nil:
		writeJSON(w, status, data)

	case errors.Is(err, ErrInvalidID),
		errors.Is(err, ErrInvalidInspectionID),
		errors.Is(err, ErrInspectionIncomplete):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, ErrInspectionNotFound),
		errors.Is(err, ErrVehicleNotFound):
		writeError(w, http.StatusNotFound, err.Error())

	case errors.Is(err, ErrInspectionCompleted),
		errors.Is(err, ErrInspectionConflict):
		writeError(w, http.StatusConflict, err.Error())

	default:
		log.Println(err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
