package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"TasksAPI/internal/handlers"
	"TasksAPI/internal/models"
	"TasksAPI/internal/store"

	"github.com/labstack/echo/v5"
)

func newTestServer() *echo.Echo {
	e := echo.New()
	Register(e, &handlers.TaskHandler{Store: store.CreateTaskStore()})
	return e
}

func performRequest(e *echo.Echo, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, req)
	return recorder
}

func TestTaskRoutesCRUD(t *testing.T) {
	e := newTestServer()

	createdResponse := performRequest(e, http.MethodPost, "/tasks", `{"title":"first task"}`)
	if createdResponse.Code != http.StatusCreated {
		t.Fatalf("POST /tasks status = %d, want %d; body: %s", createdResponse.Code, http.StatusCreated, createdResponse.Body)
	}
	var created struct {
		Data models.Task `json:"data"`
	}
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.Data.ID == "" || created.Data.Title != "first task" {
		t.Fatalf("created task = %#v, want generated ID and title", created.Data)
	}

	listResponse := performRequest(e, http.MethodGet, "/tasks", "")
	if listResponse.Code != http.StatusOK {
		t.Fatalf("GET /tasks status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	var listed struct {
		Data models.Tasks `json:"data"`
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listed.Data) != 1 || listed.Data[0].ID != created.Data.ID {
		t.Fatalf("GET /tasks = %#v, want the created task", listed.Data)
	}

	updateResponse := performRequest(e, http.MethodPut, "/tasks/"+created.Data.ID, `{"title":"updated task","done":true}`)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT /tasks/{id} status = %d, want %d; body: %s", updateResponse.Code, http.StatusOK, updateResponse.Body)
	}
	var updated struct {
		Data models.Task `json:"data"`
	}
	if err := json.Unmarshal(updateResponse.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.Data.ID != created.Data.ID || updated.Data.Title != "updated task" || !updated.Data.Done {
		t.Fatalf("updated task = %#v, want original ID and updated fields", updated.Data)
	}

	deleteResponse := performRequest(e, http.MethodDelete, "/tasks/"+created.Data.ID, "")
	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /tasks/{id} status = %d, want %d", deleteResponse.Code, http.StatusNoContent)
	}
	getResponse := performRequest(e, http.MethodGet, "/tasks/"+created.Data.ID, "")
	if getResponse.Code != http.StatusNotFound {
		t.Fatalf("GET deleted task status = %d, want %d", getResponse.Code, http.StatusNotFound)
	}
}

func TestTaskRoutesUpdatePreservesPathID(t *testing.T) {
	e := newTestServer()
	createdResponse := performRequest(e, http.MethodPost, "/tasks", `{"title":"original"}`)
	var created struct {
		Data models.Task `json:"data"`
	}
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	response := performRequest(e, http.MethodPut, "/tasks/"+created.Data.ID, `{"id":"attacker-selected-id","title":"updated"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("PUT /tasks/{id} status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var updated struct {
		Data models.Task `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.Data.ID != created.Data.ID {
		t.Fatalf("updated task ID = %q, want path ID %q", updated.Data.ID, created.Data.ID)
	}
	if getResponse := performRequest(e, http.MethodGet, "/tasks/"+created.Data.ID, ""); getResponse.Code != http.StatusOK {
		t.Fatalf("GET original task after update status = %d, want %d", getResponse.Code, http.StatusOK)
	}
	if getResponse := performRequest(e, http.MethodGet, "/tasks/attacker-selected-id", ""); getResponse.Code != http.StatusNotFound {
		t.Fatalf("GET request-supplied ID status = %d, want %d", getResponse.Code, http.StatusNotFound)
	}
}

func TestTaskRoutesMissingTask(t *testing.T) {
	e := newTestServer()
	for _, test := range []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/tasks/missing"},
		{method: http.MethodPut, path: "/tasks/missing"},
		{method: http.MethodDelete, path: "/tasks/missing"},
	} {
		t.Run(test.method, func(t *testing.T) {
			response := performRequest(e, test.method, test.path, `{"title":"task"}`)
			if response.Code != http.StatusNotFound {
				t.Errorf("%s %s status = %d, want %d", test.method, test.path, response.Code, http.StatusNotFound)
			}
		})
	}
}

func TestTaskRoutesRejectInvalidRequestBodies(t *testing.T) {
	e := newTestServer()
	for _, test := range []struct {
		method string
		path   string
	}{
		{method: http.MethodPost, path: "/tasks"},
		{method: http.MethodPut, path: "/tasks/existing"},
	} {
		t.Run(test.method, func(t *testing.T) {
			response := performRequest(e, test.method, test.path, `{invalid json`)
			if response.Code != http.StatusBadRequest {
				t.Errorf("%s %s status = %d, want %d", test.method, test.path, response.Code, http.StatusBadRequest)
			}
		})
	}
}
