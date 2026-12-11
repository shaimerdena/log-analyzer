package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"log-analyzer/internal/task"
)

func setupTestServer(t *testing.T) (*task.TaskManager, *http.ServeMux) {
	t.Helper()

	manager := task.NewTaskManager()
	handler := NewHandler(manager)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /tasks", handler.PostTask)
	mux.HandleFunc("GET /tasks/{id}", handler.GetTask)
	mux.HandleFunc("POST /tasks/{id}/cancel", handler.CancelTask)

	t.Cleanup(manager.Shutdown)

	return manager, mux
}

func validRequestBody() string {
	return `{
		"input": [
			"{\"MESSAGE\":\"Application started\",\"PRIORITY\":\"6\",\"SYSLOG_IDENTIFIER\":\"web-service\"}",
			"{\"MESSAGE\":\"Request failed\",\"PRIORITY\":\"3\",\"SYSLOG_IDENTIFIER\":\"web-service\"}"
		]
	}`
}

func performRequest(mux *http.ServeMux, method string, path string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	return rec
}

// POST /tasks

func TestPostTask(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodPost,
		"/tasks",
		validRequestBody(),
	)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s",
			http.StatusAccepted, rec.Code, rec.Body.String())
	}

	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("expected application/json, got %q", contentType)
	}

	var response struct {
		ID     int             `json:"id"`
		Status task.TaskStatus `json:"status"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.ID != 0 {
		t.Errorf("expected first task ID 0, got %d", response.ID)
	}

	if response.Status != task.Queued &&
		response.Status != task.Processing &&
		response.Status != task.Completed {
		t.Errorf("unexpected task status: %s", response.Status)
	}
}

func TestPostTaskInvalidJSON(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodPost,
		"/tasks",
		`{"input": [}`,
	)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestPostTaskEmptyInput(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodPost,
		"/tasks",
		`{"input": []}`,
	)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestPostTaskInvalidLogEntry(t *testing.T) {
	_, mux := setupTestServer(t)

	body := `{
		"input": ["{\"MESSAGE\":\"Missing priority\"}"]
	}`

	rec := performRequest(mux, http.MethodPost, "/tasks", body)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", rec.Code)
	}
}

func TestPostTaskMethodNotAllowed(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodGet,
		"/tasks",
		"",
	)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", rec.Code)
	}

	if rec.Header().Get("Allow") != http.MethodPost {
		t.Errorf("expected Allow: POST, got %q", rec.Header().Get("Allow"))
	}
}

// GET /tasks/{id}

func TestGetTask(t *testing.T) {
	_, mux := setupTestServer(t)

	postRec := performRequest(
		mux,
		http.MethodPost,
		"/tasks",
		validRequestBody(),
	)

	if postRec.Code != http.StatusAccepted {
		t.Fatalf("task creation failed: %d", postRec.Code)
	}

	var created struct {
		ID int `json:"id"`
	}

	if err := json.Unmarshal(postRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode POST response: %v", err)
	}

	path := "/tasks/" + strconv.Itoa(created.ID)

	// Wait until asynchronous processing finishes.
	var getRec *httptest.ResponseRecorder
	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		getRec = performRequest(mux, http.MethodGet, path, "")

		if getRec.Code == http.StatusOK {
			var response task.Task
			if err := json.Unmarshal(getRec.Body.Bytes(), &response); err != nil {
				t.Fatalf("failed to decode GET response: %v", err)
			}

			if response.Status == task.Completed {
				if response.Result.TotalEntries != 2 {
					t.Errorf("expected 2 entries, got %d", response.Result.TotalEntries)
				}

				if response.Result.ErrorCount != 1 {
					t.Errorf("expected 1 error, got %d", response.Result.ErrorCount)
				}
				return
			}
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("task did not complete within timeout")
}

func TestGetTaskNotFound(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodGet,
		"/tasks/999",
		"",
	)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestGetTaskInvalidID(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodGet,
		"/tasks/invalid",
		"",
	)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestGetTaskMethodNotAllowed(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodPost,
		"/tasks/1",
		"",
	)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", rec.Code)
	}
}

// POST /tasks/{id}/cancel

func TestCancelTaskInvalidID(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodPost,
		"/tasks/invalid/cancel",
		"",
	)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestCancelTaskNotProcessing(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodPost,
		"/tasks/999/cancel",
		"",
	)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected status 409, got %d", rec.Code)
	}
}

func TestCancelTaskMethodNotAllowed(t *testing.T) {
	_, mux := setupTestServer(t)

	rec := performRequest(
		mux,
		http.MethodGet,
		"/tasks/1/cancel",
		"",
	)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", rec.Code)
	}
}

// Concurrent HTTP requests

func TestConcurrentPostRequests(t *testing.T) {
	_, mux := setupTestServer(t)

	const requestCount = 20

	var wg sync.WaitGroup
	var mu sync.Mutex

	successCount := 0
	rejectedCount := 0
	unexpectedErrors := []string{}

	for i := 0; i < requestCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			rec := performRequest(
				mux,
				http.MethodPost,
				"/tasks",
				validRequestBody(),
			)

			mu.Lock()
			defer mu.Unlock()

			switch rec.Code {
			case http.StatusAccepted:
				successCount++

			case http.StatusServiceUnavailable:
				rejectedCount++

			default:
				unexpectedErrors = append(
					unexpectedErrors,
					fmt.Sprintf("unexpected status %d: %s", rec.Code, rec.Body.String()),
				)
			}
		}()
	}

	wg.Wait()

	if len(unexpectedErrors) > 0 {
		t.Fatalf("unexpected HTTP responses: %v", unexpectedErrors)
	}

	if successCount+rejectedCount != requestCount {
		t.Errorf(
			"expected %d processed requests, got %d",
			requestCount,
			successCount+rejectedCount,
		)
	}

	t.Logf(
		"Concurrent requests: %d accepted, %d rejected",
		successCount,
		rejectedCount,
	)
}
