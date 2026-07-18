package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"kuuub/api/internal/application"
	"kuuub/api/internal/domain"
)

type PodHandler struct {
	service *application.PodService
}

func NewPodHandler(service *application.PodService) *PodHandler {
	return &PodHandler{service: service}
}

// podResponse est le DTO JSON exposé par l'API — domain.Pod garde ses champs
// non exportés, encoding/json ne peut donc pas le sérialiser directement.
type podResponse struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Image     string `json:"image"`
	Status    string `json:"status"`
}

func toPodResponse(pod domain.Pod) podResponse {
	return podResponse{
		Name:      pod.Name(),
		Namespace: pod.Namespace(),
		Image:     pod.Image(),
		Status:    string(pod.Status()),
	}
}

func (h *PodHandler) Pods(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.list(w, r)
	case http.MethodPost:
		h.create(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *PodHandler) list(w http.ResponseWriter, r *http.Request) {
	pods, err := h.service.ListPods(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	responses := make([]podResponse, 0, len(pods))
	for _, pod := range pods {
		responses = append(responses, toPodResponse(pod))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}

func (h *PodHandler) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
		Image     string `json:"image"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	pod, err := h.service.CreatePod(r.Context(), req.Name, req.Namespace, req.Image)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidPodName), errors.Is(err, domain.ErrInvalidPodNamespace), errors.Is(err, domain.ErrInvalidPodImage):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(toPodResponse(pod))
}
