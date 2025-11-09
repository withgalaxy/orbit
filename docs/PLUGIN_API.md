# Plugin API Reference

Complete guide to developing Orbit plugins.

## Overview

Plugins extend Orbit's functionality via hooks inspired by Vite/Rollup. Plugins can:

- Transform files (`.md` → HTML, `.scss` → CSS)
- Handle HTTP requests (routing, templating)
- Customize HMR behavior
- Bundle and process assets
- Inject middleware into request chain

## Plugin Interface

```go
package plugin

type Plugin interface {
    Name() string
    ConfigResolved(config any) error
    ResolveId(source, importer string) (*ResolveIdResult, error)
    Load(id string) (*LoadResult, error)
    Transform(code, id string) (*TransformResult, error)
    ConfigureServer(server any) error
    HandleHotUpdate(file string) ([]string, error)
}
```

All methods required. Use `BasePlugin` for no-op defaults.

## Hook Reference

### Name() string

**When:** Plugin registration  
**Purpose:** Identify plugin (logging, debugging)  
**Return:** Unique plugin name

```go
func (p *MyPlugin) Name() string {
    return "my-plugin"
}
```

### ConfigResolved(config any) error

**When:** After config loaded, before server starts  
**Purpose:** Access final config, validate settings  
**Param:** `config` is `*config.Config` (cast it)  
**Return:** Error if config invalid

```go
func (p *MyPlugin) ConfigResolved(cfg any) error {
    config := cfg.(*config.Config)
    
    if config.Server.Port == 0 {
        return errors.New("port required")
    }
    
    p.rootDir = config.Root
    return nil
}
```

**Use cases:**
- Store config values in plugin
- Validate plugin-specific config
- Initialize based on config

### ResolveId(source, importer string) (*ResolveIdResult, error)

**When:** Module import encountered  
**Purpose:** Resolve import paths, mark as external  
**Params:**
- `source` - Import string (`"./utils"`, `"react"`)
- `importer` - File doing the importing

**Return:** `*ResolveIdResult` or `nil` to pass to next plugin

```go
type ResolveIdResult struct {
    ID          string  // Resolved absolute path
    External    bool    // Don't bundle (CDN, external lib)
    SideEffects bool    // Module has side effects
}
```

**Example:**

```go
func (p *MyPlugin) ResolveId(source, importer string) (*ResolveIdResult, error) {
    // Mark CDN imports as external
    if strings.HasPrefix(source, "https://") {
        return &ResolveIdResult{
            ID:       source,
            External: true,
        }, nil
    }
    
    // Resolve relative imports
    if strings.HasPrefix(source, "./") {
        importerDir := filepath.Dir(importer)
        resolved := filepath.Join(importerDir, source)
        return &ResolveIdResult{ID: resolved}, nil
    }
    
    return nil, nil  // Pass to next plugin
}
```

**Use cases:**
- Path resolution (node_modules, aliases)
- External dependencies (CDN, native modules)
- Virtual modules (`virtual:config`)

### Load(id string) (*LoadResult, error)

**When:** Module needs loading  
**Purpose:** Custom file loading, virtual modules  
**Param:** `id` - Resolved module ID from ResolveId  
**Return:** `*LoadResult` or `nil` to pass to next plugin

```go
type LoadResult struct {
    Code string  // File contents
    Map  string  // Source map (optional)
}
```

**Example:**

```go
func (p *MyPlugin) Load(id string) (*LoadResult, error) {
    // Virtual module
    if id == "virtual:config" {
        code := fmt.Sprintf(`export const config = %s`, p.configJSON)
        return &LoadResult{Code: code}, nil
    }
    
    // Load from database
    if strings.HasPrefix(id, "db://") {
        content, err := p.db.Get(id)
        if err != nil {
            return nil, err
        }
        return &LoadResult{Code: content}, nil
    }
    
    return nil, nil  // Default file system loading
}
```

**Use cases:**
- Virtual modules
- Database-backed content
- Remote file loading
- Custom file system logic

### Transform(code, id string) (*TransformResult, error)

**When:** After file loaded  
**Purpose:** Transform file contents  
**Params:**
- `code` - File contents (or output from previous transform)
- `id` - File path/ID

**Return:** `*TransformResult` or `nil` to skip

```go
type TransformResult struct {
    Code string  // Transformed code
    Map  string  // Source map (optional)
}
```

**Important:** Transforms are **chained**. Each plugin receives output of previous.

**Example:**

```go
func (p *MyPlugin) Transform(code, id string) (*TransformResult, error) {
    // Markdown → HTML
    if strings.HasSuffix(id, ".md") {
        html := markdown.Render([]byte(code))
        return &TransformResult{Code: string(html)}, nil
    }
    
    // SCSS → CSS
    if strings.HasSuffix(id, ".scss") {
        css, err := sass.Compile(code)
        if err != nil {
            return nil, err
        }
        return &TransformResult{Code: css}, nil
    }
    
    // JSX → JS
    if strings.HasSuffix(id, ".jsx") {
        js, err := babel.Transform(code, id)
        if err != nil {
            return nil, err
        }
        return &TransformResult{Code: js}, nil
    }
    
    return nil, nil  // Pass through unchanged
}
```

**Use cases:**
- File transpilation (TypeScript, Babel)
- Template compilation (`.gxc` → HTML)
- CSS preprocessing (SCSS, PostCSS)
- Markdown rendering
- Code minification

### ConfigureServer(server any) error

**When:** Server created, before Start()  
**Purpose:** Access server instance, add custom routes  
**Param:** `server` is `*dev_server.Server` (cast it)  
**Return:** Error if configuration fails

```go
func (p *MyPlugin) ConfigureServer(srv any) error {
    server := srv.(*dev_server.Server)
    
    // Store reference
    p.hmr = server.HMR
    p.config = server.Config
    
    // Access other server components
    fmt.Printf("Server starting on port %d\n", server.Config.Server.Port)
    
    return nil
}
```

**Use cases:**
- Store server/HMR references
- Perform setup that needs server instance
- Validate server configuration

**Note:** Don't add routes here. Use middleware instead.

### HandleHotUpdate(file string) ([]string, error)

**When:** File changed (via watcher)  
**Purpose:** Customize HMR behavior, return affected files  
**Param:** `file` - Changed file path  
**Return:** List of affected files (for granular HMR)

```go
func (p *MyPlugin) HandleHotUpdate(file string) ([]string, error) {
    // Component changed → return affected pages
    if strings.Contains(file, "/components/") {
        pages := p.tracker.GetAffectedPages(file)
        return pages, nil
    }
    
    // Config changed → full reload
    if filepath.Base(file) == "config.toml" {
        p.hmr.BroadcastReload()
        return nil, nil
    }
    
    // CSS changed → style update
    if strings.HasSuffix(file, ".css") {
        content, _ := os.ReadFile(file)
        hash := computeHash(content)
        p.hmr.BroadcastStyleUpdate(file, string(content), hash)
        return nil, nil
    }
    
    return nil, nil  // Default behavior
}
```

**Use cases:**
- Component dependency tracking
- Granular HMR (CSS hot-swap)
- Custom broadcast messages
- Prevent unnecessary reloads

## BasePlugin

Embed `BasePlugin` for no-op defaults:

```go
import "github.com/withgalaxy/orbit/plugin"

type MyPlugin struct {
    plugin.BasePlugin
    // Your fields
}

// Override only what you need
func (p *MyPlugin) Name() string {
    return "my-plugin"
}

func (p *MyPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    // Your transform logic
}

// Other hooks use BasePlugin defaults (no-op)
```

## Middleware

Plugins can inject HTTP middleware:

```go
func (p *MyPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Before request
            log.Printf("Request: %s %s", r.Method, r.URL.Path)
            
            // Handle or pass through
            if strings.HasPrefix(r.URL.Path, "/api/") {
                p.handleAPI(w, r)
                return  // Don't call next
            }
            
            // After request (if not handled)
            next.ServeHTTP(w, r)
        })
    }
}

// Register it
srv.Plugins.AddMiddleware(plugin.Middleware())
```

**Execution order:** Reverse of registration (like Go middleware)

```go
srv.Plugins.AddMiddleware(logger)    // Executes 3rd
srv.Plugins.AddMiddleware(auth)      // Executes 2nd  
srv.Plugins.AddMiddleware(router)    // Executes 1st
```

## Complete Plugin Example

```go
package main

import (
    "net/http"
    "os"
    "path/filepath"
    "strings"
    
    "github.com/withgalaxy/orbit/plugin"
    "github.com/withgalaxy/orbit/hmr"
    "github.com/russross/blackfriday/v2"
)

type MarkdownPlugin struct {
    plugin.BasePlugin
    rootDir string
    hmr     *hmr.Server
}

func (p *MarkdownPlugin) Name() string {
    return "markdown"
}

func (p *MarkdownPlugin) ConfigResolved(cfg any) error {
    config := cfg.(*config.Config)
    p.rootDir = config.Root
    return nil
}

func (p *MarkdownPlugin) ConfigureServer(srv any) error {
    server := srv.(*dev_server.Server)
    p.hmr = server.HMR
    return nil
}

func (p *MarkdownPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if !strings.HasSuffix(id, ".md") {
        return nil, nil
    }
    
    html := blackfriday.Run([]byte(code))
    wrapped := "<article>" + string(html) + "</article>"
    
    return &plugin.TransformResult{Code: wrapped}, nil
}

func (p *MarkdownPlugin) HandleHotUpdate(file string) ([]string, error) {
    if strings.HasSuffix(file, ".md") {
        // Markdown files get full reload
        p.hmr.BroadcastReload()
    }
    return nil, nil
}

func (p *MarkdownPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Serve .md files as HTML
            if strings.HasSuffix(r.URL.Path, ".md") {
                p.serveMD(w, r)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

func (p *MarkdownPlugin) serveMD(w http.ResponseWriter, r *http.Request) {
    path := filepath.Join(p.rootDir, r.URL.Path)
    content, err := os.ReadFile(path)
    if err != nil {
        http.Error(w, "Not found", 404)
        return
    }
    
    // Transform through plugin
    result, _ := p.Transform(string(content), path)
    
    w.Header().Set("Content-Type", "text/html")
    w.Write([]byte(result.Code))
}

// Usage
func main() {
    cfg, _ := config.LoadConfig("orbit.toml")
    srv, _ := dev_server.New(cfg)
    
    mdPlugin := &MarkdownPlugin{}
    srv.Use(mdPlugin)
    srv.Plugins.AddMiddleware(mdPlugin.Middleware())
    
    srv.Start()
}
```

## Plugin Patterns

### Pattern 1: File Transformer

Transform specific file types.

```go
type TransformerPlugin struct {
    plugin.BasePlugin
}

func (p *TransformerPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if strings.HasSuffix(id, ".custom") {
        return &plugin.TransformResult{
            Code: processCustomFormat(code),
        }, nil
    }
    return nil, nil
}
```

### Pattern 2: Request Handler

Handle specific routes.

```go
type RouterPlugin struct {
    plugin.BasePlugin
    routes map[string]http.HandlerFunc
}

func (p *RouterPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if handler, ok := p.routes[r.URL.Path]; ok {
                handler(w, r)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

### Pattern 3: Asset Processor

Bundle and optimize assets.

```go
type AssetPlugin struct {
    plugin.BasePlugin
    bundler *bundler.Bundler
}

func (p *AssetPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if strings.HasSuffix(id, ".css") {
        asset, err := p.bundler.BundleCSS(code, id, &bundler.CSSOptions{
            Scoped: true,
        })
        if err != nil {
            return nil, err
        }
        return &plugin.TransformResult{Code: string(asset.Content)}, nil
    }
    return nil, nil
}
```

### Pattern 4: Virtual Modules

Provide runtime-generated modules.

```go
type VirtualPlugin struct {
    plugin.BasePlugin
}

func (p *VirtualPlugin) ResolveId(source, importer string) (*plugin.ResolveIdResult, error) {
    if source == "virtual:env" {
        return &plugin.ResolveIdResult{ID: "virtual:env"}, nil
    }
    return nil, nil
}

func (p *VirtualPlugin) Load(id string) (*plugin.LoadResult, error) {
    if id == "virtual:env" {
        code := fmt.Sprintf(`export const ENV = %s`, os.Getenv("ENV"))
        return &plugin.LoadResult{Code: code}, nil
    }
    return nil, nil
}
```

### Pattern 5: Component Framework

Full framework integration.

```go
type FrameworkPlugin struct {
    plugin.BasePlugin
    compiler  *Compiler
    router    *Router
    cache     *Cache
    tracker   *hmr.ComponentTracker
}

func (p *FrameworkPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if strings.HasSuffix(id, ".component") {
        html, components := p.compiler.Compile(code)
        p.tracker.TrackPageComponents(id, components)
        return &plugin.TransformResult{Code: html}, nil
    }
    return nil, nil
}

func (p *FrameworkPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            route := p.router.Match(r.URL.Path)
            if route != nil {
                p.handleRoute(w, r, route)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

func (p *FrameworkPlugin) HandleHotUpdate(file string) ([]string, error) {
    affected := p.tracker.GetAffectedPages(file)
    for _, page := range affected {
        p.cache.Invalidate(page)
    }
    return affected, nil
}
```

## Best Practices

### 1. Fail Fast

Return errors early:

```go
func (p *MyPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if !p.shouldHandle(id) {
        return nil, nil  // Early exit
    }
    
    result, err := p.process(code)
    if err != nil {
        return nil, fmt.Errorf("transform %s: %w", id, err)
    }
    
    return result, nil
}
```

### 2. Use BasePlugin

Don't implement all methods manually:

```go
// ❌ Bad
type MyPlugin struct{}
func (p *MyPlugin) Name() string { return "my" }
func (p *MyPlugin) ConfigResolved(any) error { return nil }
func (p *MyPlugin) ResolveId(string, string) (*ResolveIdResult, error) { return nil, nil }
// ... 4 more no-op methods

// ✅ Good
type MyPlugin struct {
    plugin.BasePlugin
}
func (p *MyPlugin) Name() string { return "my" }
func (p *MyPlugin) Transform(code, id string) (*TransformResult, error) {
    // Only implement what you need
}
```

### 3. Cache Expensive Operations

```go
type MyPlugin struct {
    plugin.BasePlugin
    cache map[string]*Result
    mu    sync.RWMutex
}

func (p *MyPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    hash := computeHash(code)
    
    p.mu.RLock()
    if cached, ok := p.cache[hash]; ok {
        p.mu.RUnlock()
        return cached, nil
    }
    p.mu.RUnlock()
    
    result := p.expensiveTransform(code)
    
    p.mu.Lock()
    p.cache[hash] = result
    p.mu.Unlock()
    
    return result, nil
}
```

### 4. Coordinate with HMR

```go
func (p *MyPlugin) HandleHotUpdate(file string) ([]string, error) {
    // Determine update type
    switch {
    case strings.HasSuffix(file, ".css"):
        content, _ := os.ReadFile(file)
        p.hmr.BroadcastStyleUpdate(file, string(content), hash(content))
        
    case strings.HasSuffix(file, ".js"):
        p.hmr.BroadcastScriptReload(file)
        
    default:
        p.hmr.BroadcastReload()
    }
    
    return nil, nil
}
```

### 5. Namespace Virtual Modules

```go
// ✅ Good
"virtual:config"
"framework:runtime"
"plugin:my-plugin/helper"

// ❌ Bad
"config"  // Could conflict
"helper"  // Too generic
```

### 6. Provide Type Safety

```go
func (p *MyPlugin) ConfigResolved(cfg any) error {
    config, ok := cfg.(*config.Config)
    if !ok {
        return fmt.Errorf("invalid config type: %T", cfg)
    }
    // Use config safely
}
```

### 7. Clean Up Resources

```go
type MyPlugin struct {
    plugin.BasePlugin
    db *sql.DB
}

func (p *MyPlugin) Close() error {
    if p.db != nil {
        return p.db.Close()
    }
    return nil
}

// Plugin container should call Close() on shutdown
```

## Testing Plugins

```go
func TestMarkdownPlugin(t *testing.T) {
    p := &MarkdownPlugin{}
    
    input := "# Hello\n\nWorld"
    result, err := p.Transform(input, "test.md")
    
    if err != nil {
        t.Fatal(err)
    }
    
    if !strings.Contains(result.Code, "<h1>Hello</h1>") {
        t.Error("Expected H1 tag")
    }
}

func TestPluginMiddleware(t *testing.T) {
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
}
```

## Common Pitfalls

### ❌ Modifying server after Start()

```go
func (p *MyPlugin) ConfigureServer(srv any) error {
    server := srv.(*dev_server.Server)
    
    // ❌ Starting goroutines here can cause races
    go p.backgroundTask(server)
    
    return nil
}
```

**Fix:** Start background tasks in a separate initialization method called after Start().

### ❌ Not checking return values

```go
func (p *MyPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    // ❌ Ignoring previous plugins
    return &plugin.TransformResult{Code: p.transform(code)}, nil
}
```

**Fix:** Transform hooks chain. Return `nil, nil` to pass through.

### ❌ Blocking in hooks

```go
func (p *MyPlugin) HandleHotUpdate(file string) ([]string, error) {
    // ❌ Blocking operation delays HMR
    time.Sleep(5 * time.Second)
    return nil, nil
}
```

**Fix:** Perform expensive operations asynchronously, trigger HMR immediately.

### ❌ Not handling errors

```go
func (p *MyPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    result := riskyOperation(code)  // ❌ No error check
    return &plugin.TransformResult{Code: result}, nil
}
```

**Fix:** Always check and return errors.

## Reference Implementations

- **Galaxy Plugin:** Full framework integration ([source](https://github.com/withgalaxy/galaxy/tree/main/pkg/orbit))
- **Markdown Plugin:** See [EXAMPLES.md](./EXAMPLES.md#markdown-plugin)

---

**Next:** [CONFIGURATION.md](./CONFIGURATION.md) for config options  
**See also:** [ARCHITECTURE.md](./ARCHITECTURE.md) for plugin lifecycle
