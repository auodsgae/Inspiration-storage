package library

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"strings"
	"testing"
)

func TestClipboardRequiresMarkedNativePostsWithSupportedData(t *testing.T) {
	var copiedType string
	var copied []byte
	h, err := New(t.TempDir(), testAssets, nil, Options{
		Copy: func(contentType string, data []byte) error {
			copiedType, copied = contentType, data
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	const source = "https://example.com/design"
	link := func() *http.Request {
		return request(http.MethodPost, "/api/clipboard", strings.NewReader(source), "text/plain; charset=utf-8")
	}
	requireError(t, send(h, request(http.MethodGet, "/api/clipboard", nil, "")), 405, "methodNotAllowed")
	unmarked := link()
	unmarked.Header.Del("X-Inspiration-Request")
	requireError(t, send(h, unmarked), 400, "invalidRequest")
	crossOrigin := link()
	crossOrigin.Header.Set("Origin", "https://example.com")
	requireError(t, send(h, crossOrigin), 400, "invalidRequest")
	requireError(t, send(h, request(http.MethodPost, "/api/clipboard", strings.NewReader("file:///tmp/example"), "text/plain")), 400, "copyFailed")
	requireError(t, send(h, request(http.MethodPost, "/api/clipboard", strings.NewReader("garbage"), "image/png")), 400, "copyFailed")
	if copiedType != "" {
		t.Fatal("an invalid request called the clipboard")
	}

	w := send(h, link())
	if w.Code != http.StatusOK || stateResponse(t, w)["copied"] != true || copiedType != "text/plain" || string(copied) != source {
		t.Fatalf("unexpected clipboard result: %d %s", w.Code, w.Body)
	}

	var raster bytes.Buffer
	if err := png.Encode(&raster, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	w = send(h, request(http.MethodPost, "/api/clipboard", bytes.NewReader(raster.Bytes()), "image/png"))
	if w.Code != http.StatusOK || copiedType != "image/png" || !bytes.Equal(copied, raster.Bytes()) {
		t.Fatalf("PNG was not copied: %d %s", w.Code, w.Body)
	}
}
