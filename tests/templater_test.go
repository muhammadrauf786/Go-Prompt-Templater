package main

import (
	"strings"
	"testing"
)

func TestTemplater(t *testing.T) {
	engine := NewPromptEngine()
	
	err := engine.RegisterTemplate("test", "Hello {{.Name}}")
	if err != nil {
		t.Fatalf("Failed to register template: %v", err)
	}

	res, err := engine.Generate("test", map[string]string{"Name": "World"})
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	if res != "Hello World" {
		t.Errorf("Expected 'Hello World', got '%s'", res)
	}

	// Test missing key
	_, err = engine.Generate("test", map[string]string{"Wrong": "World"})
	if err == nil {
		t.Error("Expected error for missing key, got nil")
	} else if !strings.Contains(err.Error(), "map has no entry for key") {
		t.Errorf("Expected map missing key error, got: %v", err)
	}
}
