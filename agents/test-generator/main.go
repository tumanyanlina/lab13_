package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync/atomic"

	"github.com/nats-io/nats.go"
)

type Task struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	ModuleName  string `json:"module_name"`
	Description string `json:"description"`
	Language    string `json:"language"`
}

type Result struct {
	TaskID    string   `json:"task_id"`
	Success   bool     `json:"success"`
	TestCases []string `json:"test_cases"`
	Count     int      `json:"count"`
	Error     string   `json:"error,omitempty"`
}

var tasksProcessed atomic.Int64

func generateTestCases(task Task) ([]string, error) {
	if strings.TrimSpace(task.Description) == "" {
		return nil, fmt.Errorf("description is empty")
	}

	if task.Language != "go" && task.Language != "python" {
		return nil, fmt.Errorf("unsupported language: %s", task.Language)
	}

	cases := []string{
		fmt.Sprintf("test_%s_success", task.ModuleName),
		fmt.Sprintf("test_%s_empty_input", task.ModuleName),
		fmt.Sprintf("test_%s_invalid_input", task.ModuleName),
	}

	return cases, nil
}

func setupLogger(instanceID string) {
	logFile, err := os.OpenFile(
		fmt.Sprintf("agent-%s.log", instanceID),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		log.Fatalf("[ERROR] failed to open log file: %v", err)
	}
	multi := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multi)
	log.SetPrefix(fmt.Sprintf("[instance:%s] ", instanceID))
}

func main() {
	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		instanceID = "1"
	}

	setupLogger(instanceID)

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}

	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("[ERROR] failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	log.Printf("[INFO] test-generator connected to NATS at %s", natsURL)

	nc.QueueSubscribe("tasks.generate", "test-generator-group", func(m *nats.Msg) {
		var task Task
		if err := json.Unmarshal(m.Data, &task); err != nil {
			log.Printf("[ERROR] failed to parse task: %v", err)
			return
		}

		log.Printf("[INFO] received task %s for module %s", task.ID, task.ModuleName)

		cases, err := generateTestCases(task)

		var result Result
		if err != nil {
			log.Printf("[ERROR] task %s failed: %v", task.ID, err)
			result = Result{TaskID: task.ID, Success: false, Error: err.Error()}
		} else {
			tasksProcessed.Add(1)
			log.Printf("[INFO] task %s completed: %d test cases generated, total processed: %d",
				task.ID, len(cases), tasksProcessed.Load())
			result = Result{TaskID: task.ID, Success: true, TestCases: cases, Count: len(cases)}
		}

		response, _ := json.Marshal(result)
		nc.Publish("tasks.completed", response)
	})

	log.Printf("[INFO] test-generator listening on tasks.generate (queue group: test-generator-group)")
	select {}
}