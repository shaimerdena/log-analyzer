package task

import (
	"log-analyzer/internal/analyzer"
)

type TaskStatus string

const (
	Pending    TaskStatus = "Pending"
	Queued     TaskStatus = "Queued"
	Processing TaskStatus = "Processing"
	Completed  TaskStatus = "Completed"
	Failed     TaskStatus = "Failed"
	Canceled   TaskStatus = "Canceled"
)

type Task struct {
	ID     int                     `json:"id"`
	Input  []string                `json:"input"`
	Status TaskStatus              `json:"status"`
	Result analyzer.AnalysisResult `json:"result"`
	Err    string                  `json:"error,omitempty"`
}
