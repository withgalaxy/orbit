# Orbit

**Framework-agnostic dev server for Go web frameworks** (like Vite for JavaScript).

Orbit provides a modern development experience for Go-based web frameworks with hot module replacement, plugin-based extensibility, and Vite-inspired architecture—all while remaining completely framework-agnostic.

## Why Orbit?

- **🔥 Hot Module Replacement** - WebSocket-based HMR with granular updates (CSS, templates, components)
- **🔌 Plugin Architecture** - Vite-like plugin API with transform hooks and middleware
- **⚡ Fast Rebuilds** - File watching with intelligent debouncing and caching
- **📦 Asset Bundling** - CSS/JS bundling with scoped styles and transforms
- **🎯 WASM Support** - Built-in Go→WASM compilation with TinyGo support
- **🛠️ Framework Agnostic** - Works with any Go web framework via plugins
- **⚙️ TOML Config** - Familiar Vite-style configuration

## Installation

```bash
go get github.com/withgalaxy/orbit
```

## Quick Start

### Basic Server

```go
package main

import (
    "log"
    "github.com/withgalaxy/orbit/config"
    "github.com/withgalaxy/orbit/dev_server"
)

func main() {
    cfg, _ := config.LoadConfig("orbit.toml")
    
    srv, err := dev_server.New(cfg)
    if err != nil {
        log.Fatal(err)
    }
    
    if err := srv.Start(); err != nil {
        log.Fatal(err)
    }
}
```

### With a Plugin

```go
type MyPlugin struct {
    plugin.BasePlugin
}

func (p *MyPlugin) Name() string {
    return "my-plugin"
}

func (p *MyPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    // Transform code (e.g., .md → HTML)
    transformed := processMarkdown(code)
    return &plugin.TransformResult{Code: transformed}, nil
}

// Use it
srv.Use(&MyPlugin{})
```

## Configuration

Create `orbit.toml`:

```toml
root = "."
base = "/"
publicDir = "public"
cacheDir = ".orbit"

[server]
port = 5173
host = "localhost"
cors = true
strictPort = false
open = false

[hmr]
enabled = true
protocol = "ws"
path = "/__hmr"

[build]
outDir = "dist"
assetsDir = "assets"
sourcemap = false
minify = true
cssCodeSplit = true
target = "es2015"
```

See [CONFIGURATION.md](./docs/CONFIGURATION.md) for full reference.

## Features in Detail

### Hot Module Replacement

WebSocket-based HMR with granular update types:

- **Full reload** - When page structure changes
- **Style updates** - CSS hot-swapping without reload
- **Script reload** - JS module updates
- **Template updates** - Server-side template changes
- **Component updates** - Granular component HMR with dependency tracking
- **WASM reload** - Hot-swap WASM modules

### Plugin System

Vite-inspired plugin API with hooks:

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

Plugins can:
- Transform files (`.md` → HTML, `.scss` → CSS)
- Add middleware to request chain
- Customize HMR behavior
- Bundle and optimize assets

See [PLUGIN_API.md](./docs/PLUGIN_API.md) for complete guide.

### Asset Bundling

Built-in bundler with transform pipeline:

- **CSS bundling** with scoped styles via `data-scope-*` attributes
- **JS bundling** with transform hooks
- **WASM compilation** (TinyGo or standard Go) with caching
- **Content hashing** for cache busting (`styles-a3f2b1c8.css`)

See [BUNDLER.md](./docs/BUNDLER.md) for details.

### Component Tracking

Intelligent component dependency tracking for granular HMR:

- Tracks which pages use which components
- Only reloads affected pages when component changes
- Hash-based change detection
- Automatic dependency graph maintenance

## Architecture

```
orbit/
├── config/          # TOML configuration parsing and defaults
├── dev_server/      # HTTP server, routing, static files, file watching
├── hmr/             # WebSocket HMR server, protocol, component tracking
├── plugin/          # Plugin interface, container, middleware chain
├── bundler/         # CSS/JS bundling with transform pipeline
└── wasm/            # Go→WASM compilation with caching
```

**Request Flow:**
```
Client Request → Middleware Chain → Plugin Handlers → Static Files → Response
```

**HMR Flow:**
```
File Change → Watcher → Plugin HandleHotUpdate → HMR Broadcast → Client Update
```

See [ARCHITECTURE.md](./docs/ARCHITECTURE.md) for deep dive.

## Framework Integration

Orbit is framework-agnostic. Framework authors implement the `Plugin` interface:

```go
type GalaxyPlugin struct {
    plugin.BasePlugin
    compiler *Compiler
    router   *Router
}

func (p *GalaxyPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if strings.HasSuffix(id, ".gxc") {
        html, _ := p.compiler.Compile(code)
        return &plugin.TransformResult{Code: html}, nil
    }
    return nil, nil
}

func (p *GalaxyPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if p.router.Match(r.URL.Path) {
                p.handlePage(w, r)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

See [Galaxy](https://github.com/withgalaxy/galaxy) as reference implementation.

## Testing

Current test coverage:
- `config`: 83.3%
- `hmr`: 76.9%
- `plugin`: 79.1%
- `dev_server`: 52.2%

```bash
go test ./... -v
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

See [TESTING.md](./docs/TESTING.md) for testing guide.

## Comparison to Vite

| Feature | Vite | Orbit |
|---------|------|-------|
| **HMR** | ✅ WebSocket | ✅ WebSocket |
| **Plugins** | ✅ Rollup-style hooks | ✅ Similar API |
| **Config** | ✅ TypeScript/JS | ✅ TOML |
| **Dev Server** | ✅ HTTP/2, middleware | ✅ HTTP, middleware |
| **File Watching** | ✅ chokidar | ✅ fsnotify |
| **Bundling** | ✅ Rollup/esbuild | ✅ Built-in + transforms |
| **Language** | JavaScript/TypeScript | Go |
| **Target** | Frontend frameworks | Go web frameworks |

## Documentation

- [Architecture Guide](./docs/ARCHITECTURE.md) - Design principles and module deep dive
- [Plugin API](./docs/PLUGIN_API.md) - Complete plugin development guide
- [Configuration Reference](./docs/CONFIGURATION.md) - All config options
- [HMR Protocol](./docs/HMR_PROTOCOL.md) - WebSocket protocol specification
- [Bundler Guide](./docs/BUNDLER.md) - Asset bundling and transforms
- [Examples](./docs/EXAMPLES.md) - Complete working examples
- [FAQ](./docs/FAQ.md) - Common questions
- [Migration Guide](./docs/MIGRATION_GUIDE.md) - Migrating from custom dev servers
- [Contributing](./docs/CONTRIBUTING.md) - Development guide

## Examples

See [docs/EXAMPLES.md](./docs/EXAMPLES.md) for complete examples including:
- Basic dev server
- Custom plugins
- Markdown support
- Framework integration
- Multiple middleware
- Custom HMR behavior

## FAQ

**Q: How is this different from Vite?**  
A: Orbit brings Vite's DX to Go web frameworks. Vite targets frontend JS frameworks; Orbit targets backend Go frameworks.

**Q: Can I use this with my framework?**  
A: Yes! Implement the `Plugin` interface. See Galaxy as reference.

**Q: What about production builds?**  
A: Currently dev-only. Build mode coming soon.

See [FAQ.md](./docs/FAQ.md) for more.

## Roadmap

- [ ] Build mode with static site generation
- [ ] Plugin API v2 with buildStart/buildEnd hooks
- [ ] Module graph for optimized HMR
- [ ] HTTP/2 support
- [ ] Better error overlay
- [ ] Performance optimizations

## Contributing

Contributions welcome! See [CONTRIBUTING.md](./docs/CONTRIBUTING.md).

## License

MIT

---

Built for the [Galaxy](https://github.com/withgalaxy/galaxy) framework ecosystem.
