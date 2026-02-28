# Go Custom Prompt Template Engine (Go Prompt Templater)

![License](https://img.shields.io/badge/license-MIT-blue.svg)

## Description
High-performance Go applications shouldn't rely on slow Python wrappers to format LLM prompts. This custom engine uses Go's native `text/template` library to inject structs or maps into dynamic string templates securely and efficiently, preparing them for inference.

## Features
- **Dynamic Injection:** Inject variables using `{{.Variable}}` syntax.
- **Strict Execution:** Safely catches missing fields (`Option("missingkey=error")`) to avoid sending malformed prompts to expensive APIs.
- **System/User Parsing:** Easily manages multi-role prompt construction.

## Setup
1. Install Go 1.20+
2. Run the tests:
```bash
cd tests
go test
```

## Usage
Run the script to generate a prompt:
```bash
go run src/templater.go
```
