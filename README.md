# log-analyzer

## Checkpoint 1 - MVP

Log Analyzer is a lightweight, in-memory log analysis tool written in Go. It processes plain-text log entries, validates their format, and generates a structured summary to help identify errors and understand application events.

### Core Features

- **Log Parsing:** Parse log entries and extract the severity level, component, and message.
- **Input Validation:** Reject empty input and malformed log entries.
- **Log Analysis:** Calculate the total number of entries, count entries by severity level (`INFO`, `WARN`, `ERROR`), and identify components with the most errors.
- **Task Management:** Create tasks with unique IDs, store them in memory, and retrieve them by ID.
- **Task Lifecycle:** Track task states from `Pending` to `Processing` and `Completed`.
- **Error Handling:** Handle invalid input, missing tasks, and invalid state transitions using Go's error-handling mechanisms.
- **Unit Testing:** Test core functionality, error scenarios, analysis results, and independent task processing using Go's standard `testing` package.

### Task Lifecycle

Each task follows a simple lifecycle:

1. **Pending** — The task has been created, validated, and stored in memory. It is waiting to be processed.
2. **Processing** — The analyzer processes the task's log entries and generates an analysis result.
3. **Completed** — Processing has finished successfully, and the analysis result is stored in the task.

A task can only be processed while it is in the `Pending` state. Attempts to process a task again or perform invalid operations return an error.

### Scope

The MVP focuses on synchronous task processing and in-memory storage. It does not require a database, external APIs, or additional infrastructure.

---

## Checkpoint 2 — Concurrent Task Processing

Checkpoint 2 extends the MVP by introducing asynchronous task processing through a worker pool. Instead of processing each task immediately and synchronously, tasks can be submitted to a queue and processed concurrently by multiple workers.

### Core Features

- **Worker Pool:** Implement a fixed-size worker pool consisting of three workers to process tasks concurrently.
- **Task Queue:** Introduce a buffered channel with a capacity of five tasks to manage pending submissions.
- **Asynchronous Submission:** Submit tasks for processing without waiting for the analysis to finish.
- **Task Lifecycle:** Extend the lifecycle with `Queued` and `Failed` states to track asynchronous execution and processing failures.
- **Queue Management:** Reject task submissions when the queue is full and restore the task to its `Pending` state.
- **Concurrency Safety:** Protect shared task data and task ID generation using synchronization mechanisms to prevent data races.
- **Task Isolation:** Ensure that tasks are processed independently and that one task's processing does not interfere with other tasks.
- **Graceful Shutdown:** Stop accepting new tasks, process already accepted tasks, and wait for workers to finish before shutting down.
- **Backward Compatibility:** Preserve synchronous task processing functionality from Checkpoint 1.
- **Concurrent Testing:** Test asynchronous processing, queue capacity, duplicate submissions, concurrent task access, and shutdown behavior using Go's standard `testing` package and race detector.

### Task Lifecycle

Tasks now follow an extended lifecycle:

1. **Pending** — The task has been created, validated, and stored in memory.
2. **Queued** — The task has been successfully submitted to the task queue and is waiting for a worker.
3. **Processing** — A worker has picked up the task and started analyzing its log entries.
4. **Completed** — Processing has finished successfully, and the analysis result is stored.
5. **Failed** — Processing has failed, and the error is recorded in the task.

Invalid state transitions and duplicate task submissions are rejected.

### Worker Pool Architecture

The TaskManager manages task storage, task submission, the task queue, and worker lifecycle.

- The task queue uses a buffered channel with a capacity of five.
- Three workers consume task IDs from the queue.
- Workers process tasks independently and update their status and analysis results.
- Shared task data is protected by mutexes to ensure concurrency safety.
- The queue uses a non-blocking submission mechanism to reject tasks when capacity is exhausted.

### Shutdown Behavior

The TaskManager supports graceful shutdown:

- New task creation and submissions are rejected after shutdown begins.
- The task queue is closed.
- Workers finish processing tasks that were already accepted into the queue.
- Shutdown waits for all workers to exit before returning.
- Repeated shutdown calls are handled safely.

### Scope

Checkpoint 2 focuses on concurrent task processing, in-memory task management, synchronization, queue management, and worker lifecycle. The project remains self-contained and does not require a database, external APIs, HTTP endpoints, or additional infrastructure.

---

## Checkpoint 3 — HTTP API and Application Lifecycle

Checkpoint 3 extends the project by introducing an HTTP API for asynchronous task submission and result retrieval. It also adds context-based cancellation, task processing timeouts, and application-level graceful shutdown.

### Core Features

- **HTTP API:** Provide endpoints for submitting analysis tasks and retrieving task information.
- **Asynchronous Processing:** Accept task submissions without waiting for analysis to finish.
- **Task Retrieval:** Allow clients to check task status and access analysis results using task IDs.
- **Request Validation:** Validate request bodies and reject malformed or invalid input.
- **Error Handling:** Return appropriate HTTP responses for invalid requests, missing tasks, and rejected submissions.
- **Task Cancellation:** Allow processing tasks to be canceled using context cancellation.
- **Processing Timeout:** Apply a timeout to task processing to prevent tasks from running indefinitely.
- **Graceful Application Shutdown:** Stop accepting new requests and allow accepted tasks to finish before terminating workers.
- **HTTP Testing:** Verify API behavior, task processing, error responses, and application lifecycle using automated tests.

### Task Lifecycle

Tasks follow an extended lifecycle that includes asynchronous submission, processing, and cancellation:

1. **Pending** — The task has been created and stored in memory. It has not yet been submitted for processing.
2. **Queued** — The task has been successfully submitted to the task queue and is waiting for an available worker.
3. **Processing** — A worker has picked up the task and started analyzing its log entries.
4. **Completed** — Processing has finished successfully, and the analysis result is stored in the task.
5. **Failed** — Processing has failed due to an error, and the error is recorded in the task.
6. **Canceled** — Processing has been canceled or the task's processing timeout has expired.

The HTTP API allows clients to submit tasks asynchronously and retrieve their current status and analysis results using task IDs.

A task can only be canceled while it is being processed. Canceled or timed-out tasks are not marked as `Completed`.

### HTTP API

The API provides the following operations:

- `POST /tasks` — Submit a new log analysis task for asynchronous processing.
- `GET /tasks/{id}` — Retrieve the current status and result of a task.

A successful task submission returns a task ID and its current status. Clients can use the task ID to retrieve the task later and check whether processing has completed.

### Cancellation and Timeout Behavior

Task processing uses Go's `context` package to support cancellation and deadlines.

- Each task receives a processing context with a timeout of 10 seconds.
- The analyzer checks the context during processing and stops when cancellation or timeout is detected.
- Processing tasks can be canceled through the task manager.
- Canceled or timed-out tasks are marked as `Canceled` and store the corresponding error.
- A canceled task is not marked as `Completed`.

The processing timeout begins when a worker starts processing the task, rather than when the task is submitted to the queue.

### Graceful Shutdown

The application supports graceful shutdown to manage the HTTP server and worker pool lifecycle.

- Stop accepting new task submissions.
- Begin shutting down the HTTP server.
- Stop accepting new tasks in the task manager.
- Allow already accepted tasks to finish processing.
- Close the task queue and wait for workers to exit.
- Handle repeated shutdown calls safely.

Graceful shutdown allows accepted tasks to complete before the application exits, as long as the shutdown process is not interrupted by its termination deadline.

### HTTP API and Worker Pool

The HTTP API interacts with the `TaskManager`, which manages task storage, task submission, and worker lifecycle.

- The HTTP handler validates incoming requests and creates tasks.
- The task manager submits task IDs to the bounded queue.
- Workers consume task IDs and process tasks concurrently.
- Task status and analysis results are stored in memory.
- Clients retrieve task information through the HTTP API without directly interacting with workers.

### Scope

Checkpoint 3 focuses on exposing the log analysis functionality through an HTTP API and managing the application lifecycle. It includes asynchronous task submission, task status and result retrieval, context-based cancellation, processing timeouts, and graceful shutdown of the HTTP server and worker pool.
The project continues to use in-memory task storage and a bounded task queue. It does not require a database, persistent storage, external APIs, or additional infrastructure.
The scope is limited to the supported log format and the existing task processing workflow. Tasks are not persisted across application restarts.