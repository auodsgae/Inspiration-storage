package library

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"strings"
	"testing"
)

func TestClipboardAcceptsOnlyMarkedNativePNGPosts(t *testing.T) {
	var copied []byte
	h, err := New(t.TempDir(), testAssets, nil, Options{
		CopyImage: func(data []byte) error {
			copied = data
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var raster bytes.Buffer
	if err := png.Encode(&raster, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	picture := func() *http.Request {
		return request(http.MethodPost, "/api/clipboard", bytes.NewReader(raster.Bytes()), "image/png")
	}
	requireError(t, send(h, request(http.MethodGet, "/api/clipboard", nil, "")), 405, "methodNotAllowed")
	unmarked := picture()
	unmarked.Header.Del("X-Inspiration-Request")
	requireError(t, send(h, unmarked), 400, "invalidRequest")
	crossOrigin := picture()
	crossOrigin.Header.Set("Origin", "https://example.com")
	requireError(t, send(h, crossOrigin), 400, "invalidRequest")
	link := request(http.MethodPost, "/api/clipboard", strings.NewReader("https://example.com/design"), "text/plain; charset=utf-8")
	requireError(t, send(h, link), 400, "copyFailed")
	requireError(t, send(h, request(http.MethodPost, "/api/clipboard", strings.NewReader("garbage"), "image/png")), 400, "copyFailed")
	if copied != nil {
		t.Fatal("an invalid request called the clipboard")
	}

	w := send(h, picture())
	if w.Code != http.StatusOK || stateResponse(t, w)["copied"] != true || !bytes.Equal(copied, raster.Bytes()) {
		t.Fatalf("PNG was not copied: %d %s", w.Code, w.Body)
	}
}
