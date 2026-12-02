package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func resetBookmarks() {
	bookmarksMu.Lock()
	defer bookmarksMu.Unlock()
	bookmarks = []Bookmark{
		{ID: 1, Title: "Go", URL: "https://go.dev"},
		{ID: 2, Title: "Go Docs", URL: "https://go.dev/docs"},
	}
	nextID = 3
}

func performRequest(router http.Handler, method, path string, body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestBookmarksCRUD(t *testing.T) {
	resetBookmarks()
	gin.SetMode(gin.TestMode)
	router := setupRouter()

	t.Run("create", func(t *testing.T) {
		recorder := performRequest(router, http.MethodPost, "/bookmarks", []byte(`{"title":"Example","url":"https://example.com"}`))
		if recorder.Code != http.StatusCreated {
			t.Fatalf("POST /bookmarks status = %d, want %d", recorder.Code, http.StatusCreated)
		}

		var bookmark Bookmark
		if err := json.Unmarshal(recorder.Body.Bytes(), &bookmark); err != nil {
			t.Fatalf("decoding created bookmark: %v", err)
		}
		if bookmark.ID != 3 || bookmark.Title != "Example" {
			t.Fatalf("unexpected created bookmark: %#v", bookmark)
		}
	})

	t.Run("get", func(t *testing.T) {
		recorder := performRequest(router, http.MethodGet, "/bookmarks/3", nil)
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET /bookmarks/3 status = %d, want %d", recorder.Code, http.StatusOK)
		}
	})

	t.Run("update", func(t *testing.T) {
		recorder := performRequest(router, http.MethodPut, "/bookmarks/3", []byte(`{"title":"Updated","url":"https://updated.example"}`))
		if recorder.Code != http.StatusOK {
			t.Fatalf("PUT /bookmarks/3 status = %d, want %d", recorder.Code, http.StatusOK)
		}
	})

	t.Run("delete", func(t *testing.T) {
		recorder := performRequest(router, http.MethodDelete, "/bookmarks/3", nil)
		if recorder.Code != http.StatusNoContent {
			t.Fatalf("DELETE /bookmarks/3 status = %d, want %d", recorder.Code, http.StatusNoContent)
		}
		if recorder.Body.Len() != 0 {
			t.Fatalf("DELETE /bookmarks/3 returned a body: %q", recorder.Body.String())
		}
	})

	t.Run("not found", func(t *testing.T) {
		recorder := performRequest(router, http.MethodGet, "/bookmarks/999", nil)
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("GET /bookmarks/999 status = %d, want %d", recorder.Code, http.StatusNotFound)
		}
	})
}

func TestServerAddress(t *testing.T) {
	t.Setenv("PORT", "")
	if got := serverAddress(); got != ":8080" {
		t.Fatalf("serverAddress() = %q, want %q", got, ":8080")
	}

	t.Setenv("PORT", "9090")
	if got := serverAddress(); got != ":9090" {
		t.Fatalf("serverAddress() = %q, want %q", got, ":9090")
	}
}
