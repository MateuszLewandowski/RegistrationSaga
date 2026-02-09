package http

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/mlewandowski/Registration/internal/model/saga"
	"github.com/mlewandowski/Registration/internal/orchestrator"
	"go.uber.org/zap"
)

type FreeRegistrationHandler struct {
	orchestrator *orchestrator.Orchestrator
	logger       *zap.Logger
}

type FreeRegistrationRequest struct {
	FirstName      string `json:"first_name"`
	Email          string `json:"email"`
	Password       string `json:"password"`
	AccountName    string `json:"account_name"`
	TermsOfService string `json:"terms_of_service"`
}

type FreeRegistrationResponse struct {
	SagaID  uuid.UUID `json:"saga_id"`
	Status  string    `json:"status"`
	Message string    `json:"message,omitempty"`
}

func NewFreeRegistrationHandler(orchestrator *orchestrator.Orchestrator, logger *zap.Logger) *FreeRegistrationHandler {
	return &FreeRegistrationHandler{
		orchestrator: orchestrator,
		logger:       logger,
	}
}

func (h *FreeRegistrationHandler) RegisterFree(w http.ResponseWriter, r *http.Request) {
	var request FreeRegistrationRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	sagaData := saga.SagaData{
		"first_name":       request.FirstName,
		"email":            request.Email,
		"password":         request.Password,
		"account_name":     request.AccountName,
		"terms_of_service": request.TermsOfService,
	}

	saga, err := h.orchestrator.StartSaga(r.Context(), "free_registration", sagaData)
	if err != nil {
		h.logger.Error("failed to start user registration saga", zap.Error(err))
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to start registration process")
		return
	}

	response := FreeRegistrationResponse{
		SagaID:  saga.ID,
		Status:  string(saga.Status),
		Message: "Registration process started successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(response)
}

func (h *FreeRegistrationHandler) GetRegistrationStatus(w http.ResponseWriter, r *http.Request) {
	sagaID := r.URL.Query().Get("saga_id")
	if sagaID == "" {
		h.writeErrorResponse(w, http.StatusBadRequest, "saga_id is required")
		return
	}

	saga, err := h.orchestrator.GetSaga(r.Context(), sagaID)
	if err != nil {
		h.logger.Error("Failed to get saga", zap.Error(err))
		http.Error(w, "Failed to get registration status", http.StatusInternalServerError)
		return
	}

	response := FreeRegistrationResponse{
		SagaID:  saga.ID,
		Status:  string(saga.Status),
		Message: "Registration status retrieved successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *FreeRegistrationHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
