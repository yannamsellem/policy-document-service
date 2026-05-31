package http

import (
	"encoding/json"
	"net/http"

	"github.com/yannamsellem/policy-document-service/internal/application"
	"github.com/yannamsellem/policy-document-service/internal/domain"
)

type PolicyHandler struct {
	service *application.CreatePolicyService
}

func NewPolicyHandler(service *application.CreatePolicyService) *PolicyHandler {
	return &PolicyHandler{service}
}

func (h *PolicyHandler) CreatePolicy(w http.ResponseWriter, r *http.Request) {
	var input *application.CreatePolicyInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body format", http.StatusBadRequest)
		return
	}

	if input.ProductName == "" || input.CustomerEmail == "" || input.CoverageDurationMonths <= 0 {
		http.Error(w, "invalid request body all fields are required", http.StatusBadRequest)
		return
	}

	policy, err := h.service.Execute(r.Context(), input)
	if err != nil {
		switch err {
		case domain.ErrInvalidCoverageDuration, domain.ErrInvalidCustomerEmail:
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		default:
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(policy)
}

func (h *PolicyHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/policies", h.CreatePolicy)
}
