package library

import (
	"bytes"
	"image/png"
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
	if bareMIME(r.Header.Get("Content-Type")) != "image/png" {
		return failed
	}
	data, err := requestBody(w, r, 64*1024*1024, "copyFailed")
	if err != nil {
		return err
	}
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Height <= 0 || config.Width <= 0 || config.Width > 64_000_000/config.Height {
		return failed
	}
	if s.copyToClipboard == nil || s.copyToClipboard(data) != nil {
		return &APIError{"copyFailed", http.StatusServiceUnavailable}
	}
	writeJSON(w, r, http.StatusOK, []byte(`{"copied":true}`))
	return nil
}
