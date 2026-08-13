package report

import (
	"encoding/json"
	"net/http"
)

type archiveRequest struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

func NewHandler(service *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/reports/archive", func(w http.ResponseWriter, r *http.Request) {
		var request archiveRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid archive request", http.StatusBadRequest)
			return
		}
		archive, err := service.Archive(request.ID, request.Path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		json.NewEncoder(w).Encode(archive)
	})
	return mux
}
