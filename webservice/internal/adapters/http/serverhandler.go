// api/v1/servers
package httpadapter

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"webservice/internal/application/core/domain"

	"github.com/gorilla/mux"
)

func (h HttpHandler) parseServerID(r *http.Request) (uint64, error) {
	idStr, exists := mux.Vars(r)["id"]
	if !exists {
		return 0, fmt.Errorf("server ID not provided")
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid server ID")
	}

	return id, nil
}

func (h HttpHandler) listServersHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	servers, err := h.serverService.ListServers(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(servers); err != nil {
		http.Error(w, "Failed to encode servers", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)

}

func (h HttpHandler) createServerHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var server domain.Server
	if err := json.NewDecoder(r.Body).Decode(&server); err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}
	server, err := h.serverService.AddServer(ctx, server)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(server)

}

func (h HttpHandler) deleteServerHandler(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context() // cant use r context to cancel in gorutines
	serverId, ok := mux.Vars(r)["id"]
	serverIdUint, err := strconv.ParseUint(serverId, 10, 64)
	if err != nil || !ok {
		http.Error(w, "Invalid server ID", http.StatusBadRequest)
		return
	}
	if err := h.serverService.RemoveServer(ctx, serverIdUint); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK) // 204 No Content
}

func (h HttpHandler) updateServerHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var server domain.Server
	if err := json.NewDecoder(r.Body).Decode(&server); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	updatedServer, err := h.serverService.UpdateServer(ctx, server)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updatedServer)
}

func (h HttpHandler) connectServerHandler(w http.ResponseWriter, r *http.Request) {
	// логика подключения к серверу
	// например, проверка доступности сервера по hostname и порту
	var server domain.Server
	if err := json.NewDecoder(r.Body).Decode(&server); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	// Здесь должна быть логика подключения к серверу
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(server) // Возвращаем информацию о сервере
}
