package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

func main() {
    // Home page handler
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        currentTime := time.Now().Format("2006-01-02 15:04:05")
        html := fmt.Sprintf(`
            <!DOCTYPE html>
            <html>
            <head><title>Go Server</title></head>
            <body>
                <h1>Hello from Go Server!</h1>
                <p>Server Time: %s</p>
                <p>Try these endpoints:</p>
                <ul>
                    <li><a href="/health">/health</a> - Health check</li>
                    <li><a href="/api/hello">/api/hello</a> - Hello API</li>
                    <li><a href="/api/time">/api/time</a> - Time API</li>
                </ul>
            </body>
            </html>
        `, currentTime)
        w.Header().Set("Content-Type", "text/html")
        fmt.Fprint(w, html)
    })

    // Health check endpoint
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        response := map[string]interface{}{
            "status":  "healthy",
            "service": "go-http-server",
            "time":    time.Now().Unix(),
            "uptime":  "since startup",
        }
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(response)
    })

    // Hello API endpoint
    http.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
        name := r.URL.Query().Get("name")
        if name == "" {
            name = "World"
        }
        response := map[string]string{
            "message": fmt.Sprintf("Hello, %s!", name),
            "language": "Go",
        }
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(response)
    })

    // Time API endpoint
    http.HandleFunc("/api/time", func(w http.ResponseWriter, r *http.Request) {
        response := map[string]interface{}{
            "unix": time.Now().Unix(),
            "utc":  time.Now().UTC().Format(time.RFC3339),
            "local": time.Now().Format("2006-01-02 15:04:05 MST"),
        }
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(response)
    })

    // Start server
    fmt.Println("Server starting on http://localhost:8080")
    fmt.Println("Endpoints available:")
    fmt.Println("  - http://localhost:8080/")
    fmt.Println("  - http://localhost:8080/health")
    fmt.Println("  - http://localhost:8080/api/hello")
    fmt.Println("  - http://localhost:8080/api/time")
    
    if err := http.ListenAndServe(":8080", nil); err != nil {
        fmt.Printf("Server error: %v\n", err)
    }
}