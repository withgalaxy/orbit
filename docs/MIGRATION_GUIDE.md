# Migration Guide

Migrating from custom dev servers to Orbit.

## Overview

Orbit replaces custom dev server implementations with standardized infrastructure. Benefits:
- HMR built-in
- Plugin system
- Asset bundling
- Less code to maintain

## From Custom Dev Server

### Before

```go
type DevServer struct {
    server   *http.Server
    compiler *Compiler
    watcher  *fsnotify.Watcher
}

func (s *DevServer) Start() {
    // 300+ lines of custom logic
    - HTTP server setup
    - File watching
    - Reload broadcasting
    - Asset compilation
    - Request routing
}
```

### After

```go
srv, _ := dev_server.New(config)
plugin := &MyFrameworkPlugin{
    compiler: compiler,
}
srv.Use(plugin)
srv.Plugins.AddMiddleware(plugin.Middleware())
srv.Start()  // 5 lines replaces 300+
```

## Migration Steps

### 1. Install Orbit

```bash
go get github.com/withgalaxy/orbit
```

### 2. Create Plugin

Move framework-specific logic to plugin:

```go
type MyFrameworkPlugin struct {
    plugin.BasePlugin
    compiler *Compiler
    router   *Router
}
```

### 3. Implement Hooks

**Transform** (was: compile/preprocess):
```go
func (p *MyFrameworkPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if strings.HasSuffix(id, ".myext") {
        html, _ := p.compiler.Compile(code)
        return &plugin.TransformResult{Code: html}, nil
    }
    return nil, nil
}
```

**Middleware** (was: request handler):
```go
func (p *MyFrameworkPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if p.router.Match(r.URL.Path) {
                p.handleRequest(w, r)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

**HMR** (was: reload logic):
```go
func (p *MyFrameworkPlugin) HandleHotUpdate(file string) ([]string, error) {
    if strings.HasSuffix(file, ".css") {
        content, _ := os.ReadFile(file)
        p.hmr.BroadcastStyleUpdate(file, string(content), hash(content))
    }
    return nil, nil
}
```

### 4. Update CLI

**Before:**
```go
func devCommand() {
    server := NewCustomDevServer(config)
    server.Start()
}
```

**After:**
```go
func devCommand() {
    cfg, _ := config.LoadConfig("orbit.toml")
    srv, _ := dev_server.New(cfg)
    
    plugin := NewMyFrameworkPlugin()
    srv.Use(plugin)
    srv.Plugins.AddMiddleware(plugin.Middleware())
    
    srv.Start()
}
```

### 5. Migrate Config

**Before (custom format):**
```yaml
server:
  port: 5173
  watch: true
```

**After (orbit.toml):**
```toml
[server]
port = 5173

[hmr]
enabled = true
```

### 6. Update Tests

**Before:**
```go
func TestDevServer(t *testing.T) {
    srv := NewCustomDevServer(cfg)
    // Test custom server
}
```

**After:**
```go
func TestPlugin(t *testing.T) {
    plugin := &MyFrameworkPlugin{}
    result, _ := plugin.Transform(input, "test.file")
    // Test plugin logic only
}
```

## Feature Mapping

| Custom Server | Orbit |
|---------------|-------|
| HTTP server | `dev_server.Server` |
| File watcher | Built-in `fsnotify.Watcher` |
| Reload broadcast | `hmr.Server.BroadcastReload()` |
| Request routing | Plugin middleware |
| Asset compilation | Plugin `Transform()` |
| Config | `orbit.toml` |

## Common Patterns

### File Watching

**Before:**
```go
watcher, _ := fsnotify.NewWatcher()
watcher.Add("src")
go func() {
    for event := range watcher.Events {
        if event.Op&fsnotify.Write == fsnotify.Write {
            reloadClients()
        }
    }
}()
```

**After:**
```go
// Handled by Orbit automatically
// Customize via HandleHotUpdate() hook
```

### WebSocket HMR

**Before:**
```go
upgrader := websocket.Upgrader{}
conn, _ := upgrader.Upgrade(w, r, nil)
clients = append(clients, conn)

// Broadcast
for _, client := range clients {
    client.WriteJSON(ReloadMessage{})
}
```

**After:**
```go
// Access HMR server in plugin
func (p *MyPlugin) ConfigureServer(srv any) error {
    server := srv.(*dev_server.Server)
    p.hmr = server.HMR
    return nil
}

// Broadcast
p.hmr.BroadcastReload()
```

### Asset Bundling

**Before:**
```go
func bundleCSS(css string) string {
    hash := computeHash(css)
    filename := fmt.Sprintf("styles-%s.css", hash)
    os.WriteFile(filepath.Join("dist", filename), []byte(css), 0644)
    return filename
}
```

**After:**
```go
import "github.com/withgalaxy/orbit/bundler"

asset, _ := bundler.BundleCSS(css, id, &bundler.CSSOptions{
    Scoped: true,
})
// asset.Path, asset.Hash automatically set
```

## Breaking Changes

### Port Default

Orbit defaults to 5173 (Vite standard). Update if you used different port.

### Config Format

TOML instead of YAML/JSON. Convert configs.

### HMR Client

Inject `/__hmr/client.js` in HTML:
```html
<script src="/__hmr/client.js"></script>
```

### Static Files

Orbit serves from `public/` by default. Update if different.

## Rollback Plan

Keep old dev server code for 1-2 releases:

```go
func devCommand() {
    if os.Getenv("USE_LEGACY") == "true" {
        oldDevServer()  // Fallback
    } else {
        orbitDevServer()  // New default
    }
}
```

## Example: Galaxy Migration

**Commits:**
- Before: 301 lines in `pkg/server/dev.go`
- After: 76 lines in `pkg/cli/dev.go`
- Reduction: 75% less code
- Plugin: `pkg/orbit/plugin.go`

See: https://github.com/withgalaxy/galaxy

## Benefits

- **Less code:** ~70% reduction
- **Standardized:** Vite-like DX
- **Maintained:** Core infrastructure in Orbit
- **Extensible:** Plugin system
- **Tested:** Orbit has test coverage

## Support

Questions? Open issue: https://github.com/withgalaxy/orbit/issues
