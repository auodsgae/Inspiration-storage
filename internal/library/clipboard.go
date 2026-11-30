package library

import (
	"bytes"
	"image/png"
	"mime"
	"net/http"
)

func (s *library) copy(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		return methodError(w, "POST")
	}
	if err := requireWriteMarker(r); err != nil {
		return err
	}
	failed := &APIError{"copyFailed", http.StatusBadRequest}
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return failed
	}
	var limit int64
	switch contentType {
	case "image/png":
		limit = 64 * 1024 * 1024
	case "text/plain":
		limit = 8192
	default:
		return failed
	}
	data, err := requestBody(w, r, limit, "copyFailed")
	if err != nil {
		return err
	}
	switch contentType {
	case "image/png":
		config, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Height <= 0 || config.Width <= 0 || config.Width > 64_000_000/config.Height {
			return failed
		}
	case "text/plain":
		if len(data) == 0 || !originalURL(string(data)) {
			return failed
		}
	}
	if s.copyToClipboard == nil || s.copyToClipboard(contentType, data) != nil {
		return &APIError{"copyFailed", http.StatusServiceUnavailable}
	}
	writeJSON(w, r, http.StatusOK, []byte(`{"copied":true}`))
	return nil
}
