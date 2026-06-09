package httpadapter

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"time"
	"webservice/internal/application/core/domain"
)

func (h HttpHandler) pingServerHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	serverId, err := h.parseServerID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.serverService.PingServer(ctx, serverId); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)

}

func (h HttpHandler) listdirServerHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	serverId, err := h.parseServerID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "path parameter is required", http.StatusBadRequest)
		return
	}

	serverPage, err := h.serverService.ListDirectory(ctx, serverId, path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(serverPage); err != nil {
		http.Error(w, "Failed to encode server page", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)

}

func (h HttpHandler) getFileHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	serverId, err := h.parseServerID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "path query parameter is required", http.StatusBadRequest)
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "view"
	}

	fileResponse, err := h.serverService.GetFile(ctx, serverId, path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	filename := filepath.Base(path)
	if fileResponse.ContenType == "" {
		fileResponse.ContenType = getMimeTypeFromPath(filename)
	}

	if mode == "download" || !isBrowserViewable(fileResponse.ContenType) {
		h.setDownloadHeaders(w, filename, fileResponse.ToralSize)
	} else {
		h.setViewHeaders(w, filename, fileResponse.ContenType, fileResponse.ToralSize, 3600) // cache for 1 hour
	}

	w.Write(fileResponse.Content)

}

func (h HttpHandler) putFilehandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	serverId, err := h.parseServerID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "path query parameter is required", http.StatusBadRequest)
		return
	}
	err = r.ParseMultipartForm(32 << 20)
	if err != nil {
		http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to get file from form", http.StatusBadRequest)
		return
	}
	log.Printf("Received file: %s (%d bytes)", fileHeader.Filename, fileHeader.Size)
	defer file.Close()
	if err := h.serverService.PutFile(ctx, serverId, path, file); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)

}

func (h HttpHandler) startUploadHandler(w http.ResponseWriter, r *http.Request) {
	//ctx := r.Context()
	ctx, cancel := context.WithTimeout(context.TODO(), 15*time.Minute)
	defer cancel()
	serverId, err := h.parseServerID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	bodyData, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	var initReq domain.InitUploadChunkRequest
	if err := json.Unmarshal(bodyData, &initReq); err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}
	uploadId, err := h.serverService.InitChunkStream(ctx, serverId, initReq)
	if err != nil {
		http.Error(w, "Failed to initialize chunk upload: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// init request
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	response := map[string]any{
		"uploadId": uploadId, // This should be generated and returned
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	log.Println("Starting file upload for server ID:", serverId)

}

func (h HttpHandler) putChunkhandler(w http.ResponseWriter, r *http.Request) {
	serverId, err := h.parseServerID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Failed to parse multipart form: "+err.Error(), http.StatusBadRequest)
		return
	}

	fileData, _, err := r.FormFile("chunk")
	if err != nil {
		http.Error(w, "Failed to get chunk from form: "+err.Error(), http.StatusBadRequest)
		return
	}
	uploadId := r.FormValue("uploadId")
	if uploadId == "" {
		http.Error(w, "uploadId parameter is required", http.StatusBadRequest)
		return
	}

	chunkIndex, err := strconv.Atoi(r.FormValue("chunkIndex"))
	if err != nil || chunkIndex < 0 {
		http.Error(w, "Invalid or missing chunkNum parameter", http.StatusBadRequest)
		return
	}
	totalChunks, err := strconv.Atoi(r.FormValue("totalChunks"))
	if err != nil || totalChunks <= 0 {
		http.Error(w, "Invalid or missing totalChunks parameter", http.StatusBadRequest)
		return
	}

	putChunkRequest := domain.UploadChunkRequest{
		UploadId:    uploadId,
		ChunkIndex:  chunkIndex,
		TotalChunks: totalChunks,
	}
	putChunkRequest.Chunk, err = io.ReadAll(fileData)
	if err != nil {
		http.Error(w, "Failed to read chunk data: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.serverService.ChunkStream(r.Context(), serverId, putChunkRequest); err != nil {
		log.Printf("Failed to upload chunk: %v", err)
		http.Error(w, "Failed to upload chunk: "+err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("Uploading file chunk for server ID: %d, chunks %d/%d", serverId, chunkIndex+1, totalChunks)

	// Implement chunk upload logic here
	// Read the chunk from the request and process it
	// Validate chunk size, upload ID, etc.s
}
