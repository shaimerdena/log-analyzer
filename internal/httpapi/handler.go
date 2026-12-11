package httpapi

import (
	"encoding/json"
	"log"
	"log-analyzer/internal/task"
	"net/http"
	"strconv"
)

type Handler struct {
	taskManager *task.TaskManager
}

func NewHandler(tm *task.TaskManager) *Handler {
	return &Handler{
		taskManager: tm,
	}
}

type createTaskRequest struct {
	Input []string `json:"input"`
}

type createTaskResponse struct {
	ID     int             `json:"id"`
	Status task.TaskStatus `json:"status"`
}

func (h *Handler) PostTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	req := createTaskRequest{}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}
	if len(req.Input) == 0 {
		http.Error(w, "Input cannot be empty", http.StatusBadRequest)
		return
	}
	createdTask, err := h.taskManager.CreateTask(req.Input)
	if err != nil {
		http.Error(w, "503 Service Unavailable", http.StatusServiceUnavailable)
		return
	}
	err = h.taskManager.SubmitTask(createdTask.ID)
	if err != nil {
		http.Error(w, "503 Service Unavailable", http.StatusServiceUnavailable)
		return
	}
	currentTask, err := h.taskManager.GetTask(createdTask.ID)
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	data := createTaskResponse{
		ID:     currentTask.ID,
		Status: currentTask.Status,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to write response: %v", err)
		return
	}
}

func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	taskID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}
	task, err := h.taskManager.GetTask(taskID)
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("failed to encode task: %v", err)
		return
	}
}

func (h *Handler) CancelTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid task ID", http.StatusBadRequest)
		return
	}
	err = h.taskManager.CancelTask(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
	}
	w.WriteHeader(http.StatusAccepted)
}
