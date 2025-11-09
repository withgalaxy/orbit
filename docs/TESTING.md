# Testing Guide

Testing strategy for Orbit and plugins.

## Test Coverage

Current coverage:
- **config:** 83.3%
- **hmr:** 76.9%
- **plugin:** 79.1%
- **dev_server:** 52.2%

Goal: >80% across all packages

## Running Tests

```bash
# All tests
go test ./...

# Specific package
go test ./config
go test ./hmr
go test ./plugin
go test ./dev_server

# Verbose
go test -v ./...

# With coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Writing Tests

### Unit Tests

Test individual functions in isolation.

**Example:** Config loading
```go
func TestLoadConfig(t *testing.T) {
    cfg, err := config.LoadConfig("testdata/orbit.toml")
    if err != nil {
        t.Fatal(err)
    }
    
    if cfg.Server.Port != 3000 {
        t.Errorf("Expected port 3000, got %d", cfg.Server.Port)
    }
}
```

### Plugin Tests

```go
func TestMarkdownPlugin(t *testing.T) {
    p := &MarkdownPlugin{}
    
    input := "# Hello\n\nWorld"
    result, err := p.Transform(input, "test.md")
    
    if err != nil {
        t.Fatal(err)
    }
    
    if !strings.Contains(result.Code, "<h1>") {
        t.Error("Expected H1 tag")
    }
}
```

### HTTP Tests

```go
func TestMiddleware(t *testing.T) {
    p := &MyPlugin{}
    
    handler := p.Middleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("fallback"))
    }))
    
    req := httptest.NewRequest("GET", "/test", nil)
    w := httptest.NewRecorder()
    
    handler.ServeHTTP(w, req)
    
    if w.Code != 200 {
        t.Errorf("Expected 200, got %d", w.Code)
    }
    
    if w.Body.String() != "expected" {
        t.Errorf("Unexpected body: %s", w.Body.String())
    }
}
```

### HMR Tests

```go
func TestHMRServer(t *testing.T) {
    srv := hmr.NewServer()
    srv.Start()
    defer srv.Close()
    
    // Connect WebSocket
    url := "ws://localhost/__hmr"
    ws, _, err := websocket.DefaultDialer.Dial(url, nil)
    if err != nil {
        t.Fatal(err)
    }
    defer ws.Close()
    
    // Broadcast
    srv.BroadcastReload()
    
    // Read message
    var msg hmr.Message
    err = ws.ReadJSON(&msg)
    if err != nil {
        t.Fatal(err)
    }
    
    if msg.Type != hmr.MsgTypeReload {
        t.Errorf("Expected reload message, got %s", msg.Type)
    }
}
```

### Integration Tests

```go
func TestDevServer(t *testing.T) {
    cfg := config.DefaultConfig()
    cfg.Server.Port = 0 // Random port
    
    srv, err := dev_server.New(cfg)
    if err != nil {
        t.Fatal(err)
    }
    
    // Start server
    go srv.Start()
    defer srv.Close()
    
    // Wait for server
    time.Sleep(100 * time.Millisecond)
    
    // Test request
    resp, err := http.Get(fmt.Sprintf("http://localhost:%d/", cfg.Server.Port))
    if err != nil {
        t.Fatal(err)
    }
    
    if resp.StatusCode != 200 {
        t.Errorf("Expected 200, got %d", resp.StatusCode)
    }
}
```

## Test Helpers

```go
// testdata/ directory
func loadTestFile(t *testing.T, name string) string {
    data, err := os.ReadFile(filepath.Join("testdata", name))
    if err != nil {
        t.Fatal(err)
    }
    return string(data)
}

// Temporary directory
func withTempDir(t *testing.T, fn func(dir string)) {
    dir, err := os.MkdirTemp("", "orbit-test-*")
    if err != nil {
        t.Fatal(err)
    }
    defer os.RemoveAll(dir)
    
    fn(dir)
}

// Mock server
func mockServer(t *testing.T) *dev_server.Server {
    cfg := config.DefaultConfig()
    cfg.Server.Port = 0
    srv, err := dev_server.New(cfg)
    if err != nil {
        t.Fatal(err)
    }
    return srv
}
```

## Best Practices

### 1. Table-Driven Tests

```go
func TestTransform(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {"markdown", "# Hello", "<h1>Hello</h1>"},
        {"bold", "**bold**", "<strong>bold</strong>"},
        {"empty", "", ""},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := transform(tt.input)
            if result != tt.expected {
                t.Errorf("got %q, want %q", result, tt.expected)
            }
        })
    }
}
```

### 2. Cleanup Resources

```go
func TestWithServer(t *testing.T) {
    srv := startServer()
    defer srv.Close()  // Always cleanup
    
    // Test code
}
```

### 3. Use t.Helper()

```go
func assertEqual(t *testing.T, got, want interface{}) {
    t.Helper()  // Stack trace points to caller
    if got != want {
        t.Errorf("got %v, want %v", got, want)
    }
}
```

### 4. Parallel Tests

```go
func TestParallel(t *testing.T) {
    t.Parallel()  // Run in parallel
    
    // Test code
}
```

### 5. Testdata Directory

```
package/
  plugin.go
  plugin_test.go
  testdata/
    config.toml
    component.md
    expected.html
```

## Mocking

### Mock Plugin

```go
type MockPlugin struct {
    plugin.BasePlugin
    TransformFunc func(code, id string) (*plugin.TransformResult, error)
}

func (m *MockPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if m.TransformFunc != nil {
        return m.TransformFunc(code, id)
    }
    return nil, nil
}
```

### Mock HMR

```go
type MockHMR struct {
    Broadcasts []hmr.Message
}

func (m *MockHMR) BroadcastReload() {
    m.Broadcasts = append(m.Broadcasts, hmr.Message{Type: hmr.MsgTypeReload})
}
```

## Benchmarks

```go
func BenchmarkBundleCSS(b *testing.B) {
    bundler := bundler.New(".")
    css := loadTestFile(b, "large.css")
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        bundler.BundleCSS(css, "test.css", nil)
    }
}
```

Run: `go test -bench=.`

## CI/CD

`.github/workflows/test.yml`:
```yaml
name: Test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      - run: go test -v -cover ./...
```
