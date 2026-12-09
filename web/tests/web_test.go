package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"interface/web"
)

func chdirToModuleRoot(t *testing.T) {
	t.Helper()

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	if err := os.Chdir("../.."); err != nil {
		t.Fatalf("failed to change module root: %v", err)
	}

	t.Cleanup(func() {
		if err := os.Chdir(origDir); err != nil {
			t.Fatalf("failed to restore working directoru %v", err)
		}
	})
}

func TestIndexEndpoint(t *testing.T) {
	chdirToModuleRoot(t)

	mux := http.NewServeMux()
	web.SetupRoutes(mux)

	t.Run("GET / returns 200 OK", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
		}
		if !strings.Contains(rec.Body.String(), "Art Decoder") {
			t.Errorf("expected index HTML to contain page titke")
		}
	})

	t.Run("GET unknown path returns 404 Not Found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("POST / returns 405 Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
	})
}

func TestDecoderEndpoint(t *testing.T) {
	chdirToModuleRoot(t)

	mux := http.NewServeMux()
	web.SetupRoutes(mux)

	t.Run("GET /decoder returns 405 Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/decoder", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
	})

	t.Run("Post /decoder valid inputs return 202 Accepted", func(t *testing.T) {
		validCases := []struct {
			name      string
			mode      string
			recursive string
			input     string
			wantText  string
		}{
			{
				name:     "decode simple group",
				mode:     "decode",
				input:    "[5 *]",
				wantText: "*****",
			},
			{
				name:     "encode repeating characters",
				mode:     "encode",
				input:    "******",
				wantText: "[6 *]",
			},
			{
				name:      "recursive decode nested groups",
				mode:      "decode",
				recursive: "true",
				input:     "[2 [2 a]]",
				wantText:  "aaaa",
			},
			{
				name:      "recursive encode repeating blocks",
				mode:      "encode",
				recursive: "true",
				input:     "aaaaaabbbbbbaaaaaabbbbbb",
				wantText:  "[2 [6 a][6 b]]",
			},
		}

		for _, tc := range validCases {
			t.Run(tc.name, func(t *testing.T) {
				form := url.Values{}
				form.Set("mode", tc.mode)
				form.Set("encoded_text", tc.input)
				if tc.recursive != "" {
					form.Set("recursive", tc.recursive)
				}

				req := httptest.NewRequest(http.MethodPost, "/decoder", strings.NewReader(form.Encode()))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				rec := httptest.NewRecorder()

				mux.ServeHTTP(rec, req)

				if rec.Code != http.StatusAccepted {
					t.Fatalf("got status %d, want %d", rec.Code, http.StatusAccepted)
				}
				if !strings.Contains(rec.Body.String(), tc.wantText) {
					t.Errorf("expected response body to contain %q", tc.wantText)
				}
			})
		}
	})

	t.Run("POST /decoder malformed input returns 400 Bad Request", func(t *testing.T) {
		testCases := []struct {
			name      string
			mode      string
			recursive string
			input     string
		}{
			{
				name:  "unbalanced bracket in decode",
				mode:  "decode",
				input: "[5 a",
			},
			{
				name:  "nested brackets in non-recursive decode",
				mode:  "decode",
				input: "[5 [a]]",
			},
			{
				name:  "missing space in group",
				mode:  "decode",
				input: "[5a]",
			},
			{
				name:  "empty repeat string in decode",
				mode:  "decode",
				input: "[5 ]",
			},
			{
				name:  "negative count in decode",
				mode:  "decode",
				input: "[-5 a]",
			},
			{
				name:      "unbalanced after expansion in recursive decode",
				mode:      "decode",
				recursive: "true",
				input:     "[2 [2 a]",
			},
			{
				name:  "brackets rejected in encode",
				mode:  "encode",
				input: "hello [world]",
			},
			{
				name:      "brackets rejected in recursive encode",
				mode:      "encode",
				recursive: "true",
				input:     "[6 a]",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				form := url.Values{}
				form.Set("mode", tc.mode)

				form.Set("encoded_text", tc.input)
				if tc.recursive != "" {
					form.Set("recursive", tc.recursive)
				}

				req := httptest.NewRequest(http.MethodPost, "/decoder", strings.NewReader(form.Encode()))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				rec := httptest.NewRecorder()

				mux.ServeHTTP(rec, req)

				if rec.Code != http.StatusBadRequest {
					t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
				}
			})
		}
	})
}
