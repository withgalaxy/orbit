# Orbit Architecture

Complete architectural overview of Orbit's design, modules, and data flows.

## Design Principles

### 1. Framework Agnostic

Orbit is **not** a web framework. It's infrastructure that any Go framework can build upon.

- Core provides dev server, HMR, plugins, bundling
- Frameworks implement `Plugin` interface
- No framework-specific code in Orbit core
- Think: Vite (infrastructure) vs Astro/SvelteKit (frameworks)

### 2. Vite-Inspired Patterns

Borrows proven patterns from Vite:

- Plugin hooks (ResolveId, Load, Transform)
- TOML config (familiar to Vite users)
- WebSocket HMR protocol
- Middleware chain for request processing
- Development-first with build mode planned

### 3. Plugin-First Architecture

Everything extends via plugins:

- File transformations (`.md` → HTML)
- Request handling (routing, templating)
- HMR behavior customization
- Asset processing
- Middleware injection

### 4. Performance-Conscious

- File watching with debouncing
- WASM compilation caching
- Component dependency tracking
- Minimal rebuilds on changes
- Hash-based cache invalidation

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Client                               │
│  ┌──────────────┐              ┌──────────────┐             │
│  │  Browser     │◄────HTTP────►│ WebSocket    │             │
│  │  (HTML/CSS)  │              │ (HMR Client) │             │
│  └──────────────┘              └──────────────┘             │
└────────────┬─────────────────────────┬────────────────────────┘
             │                         │
             │ HTTP Request            │ WS Connection
             │                         │
┌────────────▼─────────────────────────▼────────────────────────┐
│                      Orbit Dev Server                         │
│                                                                │
│  ┌──────────────────────────────────────────────────────┐    │
│  │              HTTP Handler (dev_server/)              │    │
│  │                                                       │    │
│  │  ┌────────────────────────────────────────────────┐  │    │
│  │  │         Middleware Chain                      │  │    │
│  │  │  Plugin 1 → Plugin 2 → ... → Static Handler  │  │    │
│  │  └────────────────────────────────────────────────┘  │    │
│  └──────────────────────────────────────────────────────┘    │
│                                                                │
│  ┌──────────────────────────────────────────────────────┐    │
│  │          Plugin Container (plugin/)                  │    │
│  │  • ResolveId hooks                                   │    │
│  │  • Load hooks                                        │    │
│  │  • Transform hooks                                   │    │
│  │  • Middleware registration                           │    │
│  └──────────────────────────────────────────────────────┘    │
│                                                                │
│  ┌──────────────────────────────────────────────────────┐    │
│  │              HMR Server (hmr/)                       │    │
│  │  • WebSocket connections                             │    │
│  │  • Message broadcast                                 │    │
│  │  • Component tracking                                │    │
│  └──────────────────────────────────────────────────────┘    │
│                                                                │
│  ┌──────────────────────────────────────────────────────┐    │
│  │              Bundler (bundler/)                      │    │
│  │  • CSS bundling + scoping                            │    │
│  │  • JS bundling                                       │    │
│  │  • Transform pipeline                                │    │
│  └──────────────────────────────────────────────────────┘    │
│                                                                │
│  ┌──────────────────────────────────────────────────────┐    │
│  │          WASM Compiler (wasm/)                       │    │
│  │  • Go → WASM compilation                             │    │
│  │  • TinyGo support                                    │    │
│  │  • Build caching                                     │    │
│  └──────────────────────────────────────────────────────┘    │
│                                                                │
│  ┌──────────────────────────────────────────────────────┐    │
│  │         File Watcher (fsnotify)                      │    │
│  │  • Watch src files                                   │    │
│  │  • Debounce changes                                  │    │
│  │  • Trigger HMR                                       │    │
│  └──────────────────────────────────────────────────────┘    │
│                                                                │
│  ┌──────────────────────────────────────────────────────┐    │
│  │              Config (config/)                        │    │
│  │  • TOML parsing                                      │    │
│  │  • Defaults                                          │    │
│  └──────────────────────────────────────────────────────┘    │
└────────────────────────────────────────────────────────────────┘
```

## Module Deep Dive

### config/ - Configuration Management

**Responsibility:** Load, parse, validate TOML config files.

**Key Types:**
- `Config` - Root config struct
- `ServerConfig` - HTTP server options
- `HMRConfig` - HMR WebSocket options
- `BuildConfig` - Build/bundling options

**Functions:**
- `DefaultConfig()` - Returns defaults
- `LoadConfig(path)` - Loads from TOML file
- `SaveConfig(path)` - Writes config to file

**Data Flow:**
```
orbit.toml → LoadConfig() → Config struct → Passed to Server/Plugins
```

**Defaults:**
```go
{
    Root: ".",
    Base: "/",
    PublicDir: "public",
    CacheDir: ".orbit",
    Server: {Port: 5173, Host: "localhost"},
    HMR: {Enabled: true, Path: "/__hmr"},
    Build: {OutDir: "dist", AssetsDir: "assets"},
}
```

### dev_server/ - Development HTTP Server

**Responsibility:** Core HTTP server with file watching, routing, plugin orchestration.

**Key Types:**
- `Server` - Main dev server
- `ServerInterface` - Interface for testability

**Server struct:**
```go
type Server struct {
    Config  *config.Config
    Plugins *plugin.Container
    HMR     *hmr.Server
    Watcher *fsnotify.Watcher
    mux     *http.ServeMux
    server  *http.Server
}
```

**Core Functions:**
- `New(config)` - Initialize server
- `Start()` - Start HTTP listener and file watcher
- `Use(plugin)` - Register plugin
- `Close()` - Graceful shutdown

**Request Handling:**
```go
handleRequest(w, r) {
    // Apply plugin middleware chain
    handler := Plugins.Apply(staticHandler)
    handler.ServeHTTP(w, r)
}
```

**File Watching:**
```go
watchFiles() {
    for event := range watcher.Events {
        if event.Op & fsnotify.Write {
            debounce.Reset(100ms)
        }
    }
    // After debounce → HMR.BroadcastReload()
}
```

**Static File Strategy:**
1. Check `.galaxy/server/` for built assets (WASM, bundled CSS/JS)
2. Fall back to `public/` directory
3. 404 if not found

### hmr/ - Hot Module Replacement

**Responsibility:** WebSocket HMR protocol, client connections, component tracking.

**Key Types:**
- `Server` - WebSocket server
- `Message` - HMR protocol message
- `MessageType` - Message type enum
- `ComponentTracker` - Dependency tracking

**HMR Server:**
```go
type Server struct {
    clients   map[*websocket.Conn]bool
    broadcast chan Message
}
```

**Message Types:**
- `connect` - Client connected
- `reload` - Full page reload
- `style-update` - Hot-swap CSS
- `script-reload` - JS module reload
- `template-update` - Template changed
- `wasm-reload` - WASM module reload
- `component-update` - Component changed
- `error` - Build/compile error

**Broadcast Methods:**
```go
BroadcastReload()
BroadcastStyleUpdate(path, content, hash)
BroadcastScriptReload(path)
BroadcastTemplateUpdate(path)
BroadcastWasmReload(path, hash, moduleId)
BroadcastComponentUpdate(componentPath, componentName)
BroadcastError(message, stack)
```

**Component Tracker:**

Tracks component → page dependencies for granular HMR.

```go
type ComponentTracker struct {
    components map[string]*ComponentUsage  // comp path → usage
    pages      map[string][]string         // page → [components]
}
```

Methods:
- `TrackPageComponents(page, components)` - Record dependencies
- `GetAffectedPages(component)` - Which pages use this component?
- `UpdateComponentHash(component, hash)` - Track content changes
- `IsComponentChanged(component, content)` - Hash-based detection

**Flow:**
```
Component Change → GetAffectedPages() → BroadcastComponentUpdate()
                → Only affected pages reload
```

### plugin/ - Plugin System

**Responsibility:** Plugin interface, container, middleware chain, hook execution.

**Plugin Interface:**
```go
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

**BasePlugin:**
Embed to get no-op defaults:
```go
type MyPlugin struct {
    plugin.BasePlugin
}
// Override only needed hooks
```

**Container:**
```go
type Container struct {
    plugins     []Plugin
    middlewares []Middleware
}
```

Methods:
- `Add(plugin)` - Register plugin
- `AddMiddleware(middleware)` - Register HTTP middleware
- `Apply(handler)` - Apply middleware chain to handler
- `ResolveId/Load/Transform()` - Execute hooks across all plugins
- `HandleHotUpdate(file)` - Aggregate HMR responses

**Middleware Type:**
```go
type Middleware func(http.Handler) http.Handler
```

Standard Go middleware pattern.

**Hook Execution Order:**

1. **Server Start:**
   - ConfigResolved() called per plugin
   - ConfigureServer() called per plugin

2. **Request:**
   - Middleware chain executes (reverse order of registration)
   - Plugins can intercept requests

3. **Module Resolution:**
   - ResolveId() → first non-nil result wins
   - Load() → first non-nil result wins
   - Transform() → **all** transforms applied in sequence

4. **File Change:**
   - HandleHotUpdate() → aggregate results from all plugins

### bundler/ - Asset Bundling

**Responsibility:** CSS/JS bundling, scoped styles, transform pipeline.

**Bundler:**
```go
type Bundler struct {
    OutDir  string
    DevMode bool
}
```

**Asset:**
```go
type Asset struct {
    Path    string  // Public URL path
    Hash    string  // Content hash (8 chars)
    Content []byte  // Bundled content
}
```

**CSS Bundling:**
```go
BundleCSS(code, id string, opts *CSSOptions) (*Asset, error)
```

Options:
- `Scoped` - Enable scoped styles
- `ScopeID` - Scope identifier
- `Transforms` - Custom transforms

Process:
1. Apply transform pipeline
2. Scope CSS if enabled: `[data-scope-{id}] { ... }`
3. Generate hash: `sha256(content)[:8]`
4. Write: `_assets/styles-{hash}.css`
5. Return asset with public path

**JS Bundling:**
```go
BundleJS(code, id string, opts *JSOptions) (*Asset, error)
```

Similar to CSS but for JavaScript.

**Transform Pipeline:**
```go
type TransformFunc func(code, id string) (string, error)

// Applied sequentially
for _, transform := range opts.Transforms {
    code, err = transform(code, id)
}
```

Plugins can inject transforms.

### wasm/ - WASM Compilation

**Responsibility:** Compile Go code to WASM, caching, TinyGo support.

**Compiler:**
```go
type Compiler struct {
    TempDir   string
    CacheDir  string
    UseTinyGo bool
}
```

**Compiled Module:**
```go
type CompiledModule struct {
    WasmPath string  // Path to .wasm file
    Hash     string  // Content hash
}
```

**Compilation Process:**
```
1. Hash source code
2. Check cache: {cacheDir}/script-{hash}.wasm exists?
   → Yes: Return cached
   → No: Continue
3. Create temp build dir
4. Write main.go, go.mod
5. Run `go mod tidy`
6. Compile:
   • TinyGo: `tinygo build -target wasm`
   • Standard: `GOOS=js GOARCH=wasm go build`
7. Move output to cache
8. Return path and hash
```

**Module Dependencies:**

For scripts that import other modules:
```go
opts := &CompileOptions{
    ModuleName:    "github.com/myorg/mymodule",
    ModuleVersion: "v1.0.0",
    ModulePath:    "/absolute/path/to/module",
}
```

Generates:
```go
module wasmscript

require github.com/myorg/mymodule v1.0.0
replace github.com/myorg/mymodule => /absolute/path
```

**Cache Invalidation:**

Hash-based. Source change → new hash → rebuild.

## Data Flows

### 1. Server Startup

```
main()
  ↓
LoadConfig("orbit.toml")
  ↓
dev_server.New(config)
  ├─→ Create fsnotify.Watcher
  ├─→ Create hmr.Server
  ├─→ Create plugin.Container
  └─→ Setup routes (/__hmr, /__hmr/client.js, /)
  ↓
srv.Use(plugin1)
srv.Use(plugin2)
  ├─→ Container.Add(plugin)
  └─→ plugin.ConfigResolved(config)
  ↓
srv.Start()
  ├─→ HMR.Start() (goroutine for broadcast)
  ├─→ watchFiles() (goroutine for fsnotify)
  ├─→ ConfigureServer() on all plugins
  └─→ http.ListenAndServe()
```

### 2. HTTP Request

```
Client Request
  ↓
Server.mux
  ├─→ /__hmr → HMR.HandleWebSocket()
  ├─→ /__hmr/client.js → serveHMRClient()
  └─→ /* → handleRequest()
           ↓
       Plugins.Apply(staticHandler)
         ↓
       Middleware Chain (plugins)
         ├─→ Plugin1.Middleware()
         ├─→ Plugin2.Middleware()
         │   └─→ May handle request (return early)
         └─→ Static Handler
             ├─→ Check .galaxy/server/{path}
             ├─→ Check public/{path}
             └─→ 404
```

### 3. Plugin Transform

```
Plugin.Transform(code, id)
  ↓
Example: Markdown Plugin
  ↓
if strings.HasSuffix(id, ".md") {
    html := renderMarkdown(code)
    return &TransformResult{Code: html}
}
  ↓
Container.Transform() chains all plugin transforms
```

### 4. File Change → HMR

```
File Modified (e.g., styles.css)
  ↓
fsnotify.Watcher.Events ← Write event
  ↓
Debounce Timer (100ms)
  ↓
Timer expires
  ↓
Plugins.HandleHotUpdate(filepath)
  ├─→ Plugin1: Determines update type
  ├─→ Plugin2: Determines affected files
  └─→ Returns: ["component.gxc", "page.gxc"]
  ↓
HMR broadcast decision:
  ├─→ .css file → BroadcastStyleUpdate(path, content, hash)
  ├─→ .js file → BroadcastScriptReload(path)
  ├─→ .wasm → BroadcastWasmReload(path, hash, id)
  ├─→ Component → BroadcastComponentUpdate(path, name)
  └─→ Other → BroadcastReload()
  ↓
WebSocket broadcast to all clients
  ↓
Client receives message, applies update
```

### 5. Component Tracking

```
Page Compilation
  ↓
Plugin detects component imports
  e.g., <MyComponent /> in page.gxc
  ↓
ComponentTracker.TrackPageComponents(
    "page.gxc",
    ["components/MyComponent.gxc"]
)
  ↓
Tracker builds dependency graph:
  pages["page.gxc"] = ["components/MyComponent.gxc"]
  components["components/MyComponent.gxc"].UsedBy["page.gxc"] = true
  ↓
Later: MyComponent.gxc changes
  ↓
ComponentTracker.GetAffectedPages("components/MyComponent.gxc")
  → Returns: ["page.gxc"]
  ↓
HMR.BroadcastComponentUpdate("components/MyComponent.gxc", "MyComponent")
  ↓
Only pages using MyComponent reload
```

### 6. CSS Bundling

```
Plugin detects <style> in component
  ↓
bundler.BundleCSS(cssCode, componentID, &CSSOptions{
    Scoped: true,
    ScopeID: "a3f2c1",
})
  ↓
1. Apply transforms (autoprefixer, minify, etc.)
2. Scope: [data-scope-a3f2c1] { ... }
3. Hash: sha256(result)[:8] → "e6a5e87f"
4. Write: .galaxy/server/_assets/styles-e6a5e87f.css
5. Return: &Asset{
     Path: "/_assets/styles-e6a5e87f.css",
     Hash: "e6a5e87f",
   }
  ↓
Plugin injects <link> tag into HTML
```

### 7. WASM Compilation

```
Plugin detects <script lang="go">...</script>
  ↓
wasm.Compiler.Compile(goCode, id, &CompileOptions{})
  ↓
1. Hash code → "b4d3f8a2"
2. Check cache: .orbit/script-b4d3f8a2.wasm exists?
   → Yes: return cached path
3. Create temp dir: /tmp/orbit-b4d3f8a2/
4. Write main.go, go.mod
5. Run: go mod tidy
6. Compile:
   TinyGo available?
     → tinygo build -o script.wasm -target wasm .
     → Standard: GOOS=js GOARCH=wasm go build -o script.wasm .
7. Copy script.wasm → .orbit/script-b4d3f8a2.wasm
8. Cleanup temp dir
9. Return: &CompiledModule{
     WasmPath: ".orbit/script-b4d3f8a2.wasm",
     Hash: "b4d3f8a2",
   }
  ↓
Plugin serves at /_assets/script-b4d3f8a2.wasm
Plugin injects WASM loader script in HTML
```

## Key Design Decisions

### Why TOML for config?
- Familiar to Vite/Rust users
- Human-readable
- Good Go support (go-toml)
- Structured better than JSON for configs

### Why WebSocket for HMR?
- Real-time bidirectional communication
- Efficient for frequent updates
- Standard browser API
- Same approach as Vite

### Why plugin middleware instead of direct routing?
- Flexibility: plugins control request handling
- Composability: multiple plugins can collaborate
- Framework-agnostic: no built-in router
- Standard Go pattern

### Why separate bundler from dev_server?
- Modularity: bundler reusable in build mode
- Testability: bundle logic isolated
- Transform pipeline: plugins inject transforms
- Framework-agnostic: any framework can use bundler

### Why component tracking?
- Performance: avoid full-page reloads
- Granular HMR: only reload what changed
- Better DX: preserve client state when possible
- Inspired by Vite module graph

### Why framework-agnostic?
- One tool, many frameworks
- Avoid duplication (each framework had own dev server)
- Standardized DX across Go ecosystem
- Plugin system allows full customization

## Performance Characteristics

### File Watching
- Debounce: 100ms (configurable via code)
- Prevents rapid-fire rebuilds during batch saves
- Single watcher instance for all files

### WASM Compilation
- First compile: ~500ms-2s (depending on code size)
- Cached compiles: <1ms (hash lookup)
- TinyGo: faster compile, smaller binary
- Standard Go: slower compile, larger binary

### HMR Broadcast
- WebSocket push: <5ms
- All connected clients updated simultaneously
- Non-blocking: doesn't delay server response

### CSS Bundling
- Scoping: simple string wrapper (fast)
- Hashing: SHA256 truncated (fast)
- Disk write: async, doesn't block request

### Component Tracking
- Hash computation: SHA256 (fast)
- Dependency lookup: O(1) map access
- Memory overhead: minimal (paths + hashes only)

## Extension Points

Where to extend Orbit:

1. **Plugins:** Primary extension mechanism
   - File transformations
   - Request handling
   - HMR customization

2. **Config:** Add custom sections
   ```toml
   [myframework]
   customOption = "value"
   ```

3. **Bundler Transforms:** Inject into pipeline
   ```go
   transforms := []TransformFunc{autoprefixer, minify}
   ```

4. **HMR Protocol:** Custom message types
   ```go
   const MsgTypeCustom MessageType = "custom-update"
   ```

5. **Middleware:** Standard Go middleware
   ```go
   func logger(next http.Handler) http.Handler { ... }
   srv.Plugins.AddMiddleware(logger)
   ```

## Future Architecture Changes

Planned improvements:

1. **Build Mode**
   - Add `buildStart`, `buildEnd`, `generateBundle` hooks
   - Static site generation
   - Asset optimization

2. **Module Graph**
   - Track all imports/dependencies
   - Smarter HMR (only reload dependent modules)
   - Circular dependency detection

3. **HTTP/2**
   - Multiplexing for parallel asset loads
   - Server push for critical assets

4. **Incremental Compilation**
   - Only recompile changed modules
   - Persistent cache across server restarts

5. **Plugin API v2**
   - More granular hooks
   - Async plugin execution
   - Plugin ordering/priority

---

See also:
- [PLUGIN_API.md](./PLUGIN_API.md) for plugin development
- [HMR_PROTOCOL.md](./HMR_PROTOCOL.md) for WebSocket protocol details
- [BUNDLER.md](./BUNDLER.md) for bundling internals
