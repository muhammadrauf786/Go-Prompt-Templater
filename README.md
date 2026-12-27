# Go Prompt Templater: Strict Prompt Templates in Go

A small Go prompt template engine built on text/template: register named system and user templates, inject a struct or map, and fail with an error when a map key is missing instead of rendering a blank prompt.

Full write-up: https://muhammadrauf.com/go-prompt-template-text-template/

## Scope, read first

The strict missing key guard is real: the engine sets missingkey=error, so a forgotten map key stops execution before a malformed prompt reaches a paid model call. The packaging is not library ready. The engine is package main in src, the test sits in a separate tests folder where it cannot see the engine and cannot compile as shipped, and the module name is local, so this is a readable example to copy from, not a dependency to import. Values are inserted verbatim with no sanitising, so prompt injection defence belongs in your handler.

## Features

- Named templates with variable injection from structs or maps
- missingkey=error strict checking for missing map keys
- System and user prompt separation in the demo
- Error wrapping that names the template that failed
- Go 1.20+, standard library only, no third party dependencies

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-Prompt-Templater.git
cd Go-Prompt-Templater
go run src/templater.go
```

## Usage

Create an engine, register a template string under a name, then generate with a struct or map. The demo registers system and user templates, renders both, then deliberately passes a map with missing keys to show the caught error. Register every template at startup, validate values before rendering, and never register template text supplied by an untrusted user.

## Testing

The shipped test in the tests folder cannot compile as laid out, because it calls the engine from a different directory. Moving the engine into an importable package with the test beside it is the first fix. Tests were read, not run, during the 2026-12-27 check because Go was not available in that environment.

## Limitations

- Package main in src plus a test in a separate folder: not importable, test cannot build as shipped, module name local
- Values inserted verbatim: no escaping, sanitising, or prompt injection defence
- Presence is checked, quality is not: empty strings and extra keys pass silently
- Registering the same name twice replaces the first template with no warning
- No file loading, embedded templates, reload, required variable listing, or token counting
- System and user are just template names: no chat message type or provider format conversion
- Template bodies are effectively code: never register untrusted template text

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Packaging the engine as a real package with compiling tests is the cleanest first contribution.

## License

MIT License. See the `LICENSE` file for details. Copyright holder Shahzad Sial as stated in that file.

Maintainer: Muhammad Rauf. Related LLM and AI automation work: https://muhammadrauf.com/ai-solutions/
