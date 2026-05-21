package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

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

func main() {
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

	nc.Subscribe("tasks.generate", func(m *nats.Msg) {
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
			log.Printf("[INFO] task %s completed: %d test cases generated", task.ID, len(cases))
			result = Result{TaskID: task.ID, Success: true, TestCases: cases, Count: len(cases)}
		}

		response, _ := json.Marshal(result)
		nc.Publish("tasks.completed", response)
	})

	log.Printf("[INFO] test-generator listening on tasks.generate")
	select {}
}