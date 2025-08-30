package httpadapter

import (
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

func getMimeTypeFromPath(fp string) string {
	ext := strings.ToLower(filepath.Ext(filepath.Base(fp)))
	if mimeType := mime.TypeByExtension(ext); mimeType != "" {
		return mimeType
	}

	// По умолчанию
	return "application/octet-stream"
}

func isBrowserViewable(mimeType string) bool {
	viewableTypes := []string{
		"text/",
		"image/",
		"video/",
		"audio/",
		"application/json",
		"application/xml",
		"application/pdf",
		"application/javascript",
	}

	for _, viewable := range viewableTypes {
		if strings.HasPrefix(mimeType, viewable) {
			return true
		}
	}

	return false
}

func (h HttpHandler) setViewHeaders(w http.ResponseWriter, filename, mimeType string, size int64, cacheTimeSecond int) {
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", cacheTimeSecond))
}

func (h HttpHandler) setDownloadHeaders(w http.ResponseWriter, filename string, size int64) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.Header().Set("Accept-Ranges", "bytes")
}
