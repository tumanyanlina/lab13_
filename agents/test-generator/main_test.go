package main

import (
	"testing"
)

func TestGenerateTestCases_Success(t *testing.T) {
	task := Task{
		ID:          "test-1",
		ModuleName:  "calculator",
		Description: "math operations module",
		Language:    "go",
	}

	cases, err := generateTestCases(task)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(cases) < 3 {
		t.Fatalf("expected at least 3 test cases, got %d", len(cases))
	}
}

func TestGenerateTestCases_EmptyDescription(t *testing.T) {
	task := Task{
		ID:          "test-2",
		ModuleName:  "calculator",
		Description: "",
		Language:    "go",
	}

	_, err := generateTestCases(task)

	if err == nil {
		t.Fatal("expected error for empty description, got nil")
	}
	if err.Error() != "description is empty" {
		t.Fatalf("expected 'description is empty', got '%s'", err.Error())
	}
}

func TestGenerateTestCases_UnsupportedLanguage(t *testing.T) {
	task := Task{
		ID:          "test-3",
		ModuleName:  "calculator",
		Description: "math operations",
		Language:    "java",
	}

	_, err := generateTestCases(task)

	if err == nil {
		t.Fatal("expected error for unsupported language, got nil")
	}
}

func TestGenerateTestCases_PythonLanguage(t *testing.T) {
	task := Task{
		ID:          "test-4",
		ModuleName:  "parser",
		Description: "text parser module",
		Language:    "python",
	}

	cases, err := generateTestCases(task)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(cases) < 3 {
		t.Fatalf("expected at least 3 test cases, got %d", len(cases))
	}
}