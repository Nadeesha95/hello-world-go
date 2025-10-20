package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	tests := []struct {
		name           string
		queryParam     string
		expectedStatus int
		expectedPart   string
	}{
		{"ValidNameAtoM", "Alice", http.StatusOK, `"message":"Hello Alice"`},
		{"ValidNameNtoZ", "Zane", http.StatusBadRequest, `"error":"Invalid Input"`},
		{"EmptyName", "", http.StatusBadRequest, `"error":"Invalid Input"`},
	}

	for _, tt := range tests {
		req := httptest.NewRequest("GET", "/hello-world?name="+tt.queryParam, nil)
		w := httptest.NewRecorder()

		helloHandler(w, req)

		res := w.Result()
		defer res.Body.Close()

		if res.StatusCode != tt.expectedStatus {
			t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectedStatus, res.StatusCode)
		}

		bodyBytes, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatalf("%s: failed to read response body: %v", tt.name, err)
		}
		body := string(bodyBytes)

		if !strings.Contains(body, tt.expectedPart) {
			t.Errorf("%s: expected body to contain %s, got %s", tt.name, tt.expectedPart, body)
		}
	}
}
