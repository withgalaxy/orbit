# Orbit

Framework-agnostic dev server for Go web frameworks (like Vite for JavaScript).

## Features

- **HMR (Hot Module Replacement)** - WebSocket-based live reload
- **Plugin System** - Vite-like plugin API for transforms and middleware
- **File Watching** - Automatic rebuild on file changes
- **Static Serving** - Efficient static file serving
- **TOML Config** - Vite-inspired configuration API

## Installation

```bash
go get github.com/cameron-webmatter/orbit
```

## Quick Start

```go
package main

import (
    "log"
    "github.com/cameron-webmatter/orbit/config"
    "github.com/cameron-webmatter/orbit/devserver"
)

func main() {
    cfg, _ := config.LoadConfig("orbit.toml")
    
    srv, err := devserver.New(cfg)
    if err != nil {
        log.Fatal(err)
    }
    
    if err := srv.Start(); err != nil {
        log.Fatal(err)
    }
}
```

## Configuration

Create `orbit.toml`:

```toml
root = "."
base = "/"
publicDir = "public"

[server]
port = 5173
host = "localhost"
cors = true

[hmr]
enabled = true
path = "/__hmr"

[build]
outDir = "dist"
sourcemap = false
```

## Plugin API

```go
type MyPlugin struct {
    plugin.BasePlugin
}

func (p *MyPlugin) Name() string {
    return "my-plugin"
}

func (p *MyPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    // Transform code here
    return &plugin.TransformResult{Code: transformed}, nil
}

// Use the plugin
srv.Use(&MyPlugin{})
```

## Architecture

```
orbit/
├── config/       # TOML configuration (Vite-like API)
├── devserver/    # HTTP server, static serving, file watching
├── hmr/          # WebSocket HMR server and protocol
└── plugin/       # Plugin system with hooks
```

## Coverage

- `config`: 83.3%
- `hmr`: 76.9%
- `plugin`: 79.1%
- `devserver`: 52.2%

## Comparison to Vite

| Feature | Vite | Orbit |
|---------|------|-------|
| HMR | ✅ WebSocket | ✅ WebSocket |
| Plugins | ✅ Rollup-style | ✅ Similar API |
| Config | ✅ TypeScript | ✅ TOML |
| Dev Server | ✅ HTTP/2, middleware | ✅ HTTP, middleware |
| File Watching | ✅ chokidar | ✅ fsnotify |
| Language | JavaScript/TS | Go |

## License

MIT
