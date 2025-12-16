# Learning Go with AI: Methodology and Reflections

## Overview of Learning Approach

I adopted an iterative, prompt-based learning strategy using AI to study
the Go programming language. The process began with fundamental concepts
and gradually advanced to more complex topics. Each new prompt built
upon knowledge gained from previous interactions, allowing for
structured and progressive learning.

------------------------------------------------------------------------

## Prompt 1: Building the Foundation

**Prompt Used:**\
*"I'm completely new to Go programming. Can you provide a
beginner-friendly guide to creating my first HTTP server, including
installation, basic syntax, and a simple example?"*

### AI Response Summary

-   Step-by-step installation instructions for major operating systems\
-   Explanation of Go's workspace and project structure\
-   A basic "Hello World" HTTP server example\
-   Clear instructions on how to run the program

### Evaluation

**Helpfulness:** 9/10\
The response provided an excellent starting point with working code and
clear explanations. However, it assumed some prior programming
knowledge, requiring additional clarification on certain syntax
elements.

### Key Takeaways

-   Executable Go programs use `package main`\
-   `func main()` is the program's entry point\
-   Go includes an HTTP server in its standard library\
-   `go run` compiles and runs code in a single command

------------------------------------------------------------------------

## Prompt 2: Resolving Errors

**Prompt Used:**\
*"When I run `go run main.go`, I get the error: 'cannot find module
providing package main'. What does this mean and how can I fix it?"*

### AI Response Summary

The error occurs because the Go module was not initialized. The solution
involved: 1. Running `go mod init <module-name>`\
2. Generating a `go.mod` file\
3. Running `go mod tidy`\
4. Re-running the application

### Evaluation

**Helpfulness:** 10/10\
The explanation immediately solved the problem while also introducing Go
modules and their importance.

### Key Takeaways

-   Go modules manage project dependencies\
-   `go.mod` serves a role similar to `package.json` in Node.js\
-   A module must be initialized before running Go code

------------------------------------------------------------------------

## Prompt 3: Adding More Features

**Prompt Used:**\
*"How can I add multiple endpoints to my Go server, including a JSON
health check and a hello endpoint with query parameters?"*

### AI Response Summary

-   Demonstrated registering multiple routes using `http.HandleFunc`\
-   Showed how to return JSON responses\
-   Explained retrieving query parameters from requests

### Evaluation

**Helpfulness:** 8/10\
The examples were practical, but the explanation of request and response
objects was minimal, requiring further clarification.

### Key Takeaways

-   Multiple routes can be defined using handler functions\
-   Query parameters are accessed via `r.URL.Query()`\
-   JSON responses require appropriate `Content-Type` headers

------------------------------------------------------------------------

## Prompt 4: Best Practices and Project Structure

**Prompt Used:**\
*"What are best practices for organizing a growing Go web server
project?"*

### AI Response Summary

-   Separate handlers into packages\
-   Use structured configuration management\
-   Implement middleware for logging and authentication\
-   Add error handling and automated tests

### Evaluation

**Helpfulness:** 7/10\
The advice was valuable but somewhat advanced for a beginner-level
project.

### Key Takeaways

-   Begin with a simple structure and refactor as needed\
-   Go favors small, well-defined packages\
-   Testing is a core part of Go development culture

------------------------------------------------------------------------

## Prompt 5: Writing Tests

**Prompt Used:**\
*"Show me how to write a basic test for an HTTP handler in Go."*

### AI Response Summary

-   Introduced Go's built-in testing framework\
-   Demonstrated handler testing using the `httptest` package

### Evaluation

**Helpfulness:** 9/10\
A strong and clear introduction to testing HTTP handlers.

### Key Takeaways

-   Test files end with `_test.go`\
-   Go includes native testing tools\
-   `httptest` simplifies HTTP testing

------------------------------------------------------------------------

## Prompt 6: Deployment Guidance

**Prompt Used:**\
*"What is the simplest way to deploy a Go server to production?"*

### AI Response Summary

-   Explained building binaries for target operating systems\
-   Highlighted Go's single-binary deployment advantage\
-   Mentioned reverse proxies and Docker as options

### Evaluation

**Helpfulness:** 8/10\
The overview was helpful, though platform-specific examples were
limited.

### Key Takeaways

-   Go applications compile into standalone binaries\
-   Cross-compilation is straightforward\
-   Deployment is simpler compared to interpreted languages

------------------------------------------------------------------------

## Common Issues and Solutions

### Port Already in Use

Occurs when a port is occupied by another process. Solutions include
terminating the process, changing the port, or allowing the OS to select
a free port.

### Import Cycles

Caused by circular package dependencies. Fixed by refactoring shared
logic into a separate package or using interfaces.

### Undefined Functions

Typically due to typos, incorrect capitalization (export rules), or
wrong package imports.

### Module and GOPATH Confusion

Modern Go development should always rely on modules (`go mod init`)
instead of GOPATH.

### Cross-Compilation Errors

Resolved by setting correct `GOOS` and `GOARCH` values during build.

### Dependency Conflicts

Solved by updating, pinning, or tidying dependencies using Go module
commands.

### VS Code Tooling Issues

Usually fixed by installing Go tools, checking settings, and restarting
the language server.

### Resource Limits and Performance Issues

Includes open file limits, goroutine leaks, and JSON marshaling
errors---typically resolved through proper configuration, exported
struct fields, and lifecycle management.

------------------------------------------------------------------------

## References and Resources

-   **Go Official Website:** Official downloads and documentation\
-   **A Tour of Go:** Interactive learning platform recommended for
    beginners

------------------------------------------------------------------------


