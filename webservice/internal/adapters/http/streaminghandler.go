package httpadapter

import (
	"log"
	"net/http"
	"strconv"
	"webservice/internal/application/core/domain"

	"github.com/gorilla/mux"
)

func (h HttpHandler) handleGetFileInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "")
	serverId, ok := mux.Vars(r)["id"]
	serverIdUint, err := strconv.ParseUint(serverId, 10, 64)
	if err != nil || !ok {
		http.Error(w, "Invalid server ID", http.StatusBadRequest)
		return
	}
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		http.Error(w, "Path parameter is required", http.StatusBadRequest)
		return
	}

	fileInfoResponse, err := h.serverService.GetFileInfo(r.Context(), serverIdUint, filePath)
	if err != nil {
		http.Error(w, "Failed to get file info: "+err.Error(), http.StatusInternalServerError)
		return
	}

	contentType := getMimeTypeFromPath(filePath)

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfoResponse.ToralSize, 10))
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
}

func (h HttpHandler) streamFileContent(w http.ResponseWriter, r *http.Request) {
	serverId, ok := mux.Vars(r)["id"]
	serverIdUint, err := strconv.ParseUint(serverId, 10, 64)
	if err != nil || !ok {
		http.Error(w, "Invalid server ID", http.StatusBadRequest)
		return
	}
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		http.Error(w, "Path parameter is required", http.StatusBadRequest)
		return
	}
	rangeHeader := r.Header.Get("Range")
	if rangeHeader == "" {
		http.Error(w, "Range header is required", http.StatusBadRequest)
		return
	}
	log.Println("Requested content range for file:", filePath, "Range:", rangeHeader)
	requestRange := domain.GetFileRangeRequest{
		Path: filePath,
	}
	if err := requestRange.ParseContentRange(rangeHeader); err != nil {
		http.Error(w, "Invalid Range header: "+err.Error(), http.StatusBadRequest)
		return
	}

	fileRangeResponse, err := h.serverService.GetFileRange(r.Context(), serverIdUint, filePath, requestRange.StartByte, requestRange.EndByte)
	if err != nil {
		http.Error(w, "Failed to get file range: "+err.Error(), http.StatusInternalServerError)
		return
	}

	contentType := getMimeTypeFromPath(filePath)

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.FormatInt(int64(len(fileRangeResponse.Chunk)), 10))
	w.Header().Set("Content-Range", fileRangeResponse.ContentRange)
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusPartialContent)
	_, err = w.Write(fileRangeResponse.Chunk)
	if err != nil {
		http.Error(w, "Failed to write file chunk: "+err.Error(), http.StatusInternalServerError)
		return
	}

}
