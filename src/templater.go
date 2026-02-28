package main

import (
	"bytes"
	"fmt"
	"log"
	"text/template"
)

// PromptEngine holds the parsed templates
type PromptEngine struct {
	templates *template.Template
}

// NewPromptEngine initializes a new engine with strict variable checking
func NewPromptEngine() *PromptEngine {
	// Option("missingkey=error") ensures we don't quietly ignore missing variables
	t := template.New("prompts").Option("missingkey=error")
	return &PromptEngine{
		templates: t,
	}
}

// RegisterTemplate adds a new template string to the engine
func (e *PromptEngine) RegisterTemplate(name, tplString string) error {
	_, err := e.templates.New(name).Parse(tplString)
	return err
}

// Generate formats the template with the provided data struct/map
func (e *PromptEngine) Generate(name string, data interface{}) (string, error) {
	var buf bytes.Buffer
	err := e.templates.ExecuteTemplate(&buf, name, data)
	if err != nil {
		return "", fmt.Errorf("failed to generate prompt '%s': %w", name, err)
	}
	return buf.String(), nil
}

type SysPromptData struct {
	Role         string
	Tone         string
	Restrictions string
}

type UserPromptData struct {
	Task     string
	Context  string
	Language string
}

func main() {
	engine := NewPromptEngine()

	// 1. Define Templates
	sysTpl := "You are an expert {{.Role}}. Your tone should be {{.Tone}}.\nStrict Rule: {{.Restrictions}}"
	userTpl := "Please perform the following task:\nTask: {{.Task}}\nContext: {{.Context}}\n\nOutput must be in {{.Language}}."

	if err := engine.RegisterTemplate("system", sysTpl); err != nil {
		log.Fatalf("Error registering system template: %v", err)
	}
	if err := engine.RegisterTemplate("user", userTpl); err != nil {
		log.Fatalf("Error registering user template: %v", err)
	}

	// 2. Generate System Prompt
	sysData := SysPromptData{
		Role:         "Senior Go Developer",
		Tone:         "professional and concise",
		Restrictions: "Do not use Python. Only write idiomatic Go.",
	}
	
	sysPrompt, err := engine.Generate("system", sysData)
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Println("--- SYSTEM PROMPT ---")
		fmt.Println(sysPrompt)
		fmt.Println("---------------------")
	}

	// 3. Generate User Prompt
	userData := UserPromptData{
		Task:     "Write a function to reverse a string.",
		Context:  "The string may contain UTF-8 runes.",
		Language: "Go",
	}

	userPrompt, err := engine.Generate("user", userData)
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Println("\n--- USER PROMPT ---")
		fmt.Println(userPrompt)
		fmt.Println("-------------------")
	}

	// 4. Demonstrate missing key error handling
	fmt.Println("\n--- ERROR HANDLING TEST ---")
	badData := map[string]string{
		"Role": "Hacker",
		// Missing Tone and Restrictions
	}
	_, err = engine.Generate("system", badData)
	if err != nil {
		fmt.Printf("Caught expected error: %v\n", err)
	}
}
