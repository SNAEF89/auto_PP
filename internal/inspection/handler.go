package inspection

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
)

type VehicleHandler struct {
	service *VehicleService
}

func NewVehicleHandler(service *VehicleService) *VehicleHandler {
	return &VehicleHandler{service: service}
}

func (h *VehicleHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /vehicles", h.Create)
	mux.HandleFunc("GET /vehicles", h.GetAll)
	mux.HandleFunc("GET /vehicles/{id}", h.GetByID)
}

func (h *VehicleHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var vehicle Vehicle

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&vehicle); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	err := h.service.Create(r.Context(), &vehicle)

	switch {
	case errors.Is(err, ErrInvalidVehicle):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, ErrDuplicateVIN):
		writeError(w, http.StatusConflict, err.Error())

	case err != nil:
		log.Println(err)
		writeError(w, http.StatusInternalServerError, "internal server error")

	default:
		writeJSON(w, http.StatusCreated, vehicle)
	}
}

func (h *VehicleHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	vehicles, err := h.service.GetAll(r.Context())

	if err != nil {
		log.Println(err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, vehicles)
}

func (h *VehicleHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid vehicle id")
		return
	}

	vehicle, err := h.service.GetByID(r.Context(), id)

	switch {
	case errors.Is(err, ErrInvalidID):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, ErrVehicleNotFound):
		writeError(w, http.StatusNotFound, err.Error())

	case err != nil:
		log.Println(err)
		writeError(w, http.StatusInternalServerError, "internal server error")

	default:
		writeJSON(w, http.StatusOK, vehicle)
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
