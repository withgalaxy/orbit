# Frequently Asked Questions

## General

### What is Orbit?

Framework-agnostic dev server for Go web frameworks. Like Vite for JavaScript, but for Go.

### How is it different from Vite?

- **Target:** Vite = frontend JS frameworks, Orbit = backend Go frameworks
- **Language:** Vite = JS/TS, Orbit = Go
- **Use case:** Vite = client apps, Orbit = server apps with Go templates

### Can I use Orbit in production?

Currently dev-only. Build mode planned but not implemented.

### Which frameworks work with Orbit?

Any Go framework can integrate via Plugin interface. Galaxy is reference implementation.

## Installation

### How do I install Orbit?

```bash
go get github.com/withgalaxy/orbit
```

### What are the dependencies?

- Go 1.21+
- fsnotify (file watching)
- gorilla/websocket (HMR)
- go-toml/v2 (config)

## Configuration

### Do I need a config file?

No. Defaults work for most cases. Config file optional for customization.

### What's the default port?

5173 (same as Vite)

### How do I change the port?

```toml
[server]
port = 3000
```

Or programmatically:
```go
cfg.Server.Port = 3000
```

### Can I disable HMR?

```toml
[hmr]
enabled = false
```

### How do I serve from a subdirectory?

```toml
base = "/my-app/"
```

Update your reverse proxy config accordingly.

## Development

### HMR not working?

Check:
1. `hmr.enabled = true`
2. WebSocket connects: check browser console
3. `/__hmr/client.js` injected in HTML
4. No proxy blocking WebSocket upgrades

### Port already in use?

```toml
[server]
strictPort = false  # Auto-find available port
```

Or manually change port.

### File changes not detected?

Check:
1. File watcher initialized
2. File in watched directory (default: `root`)
3. Not in `.gitignore` / hidden file

### CSS not hot-swapping?

Plugin must call `BroadcastStyleUpdate()` not `BroadcastReload()`.

### CORS errors?

```toml
[server]
cors = true
```

## Plugins

### How do I create a plugin?

```go
type MyPlugin struct {
    plugin.BasePlugin
}

func (p *MyPlugin) Name() string {
    return "my-plugin"
}
```

See [PLUGIN_API.md](./PLUGIN_API.md) for complete guide.

### Can I use multiple plugins?

Yes:
```go
srv.Use(plugin1)
srv.Use(plugin2)
srv.Use(plugin3)
```

### What's the execution order?

**Transform hooks:** Sequential (plugin1 → plugin2 → plugin3)  
**Middleware:** Reverse (plugin3 → plugin2 → plugin1)

### How do plugins access config?

```go
func (p *MyPlugin) ConfigResolved(cfg any) error {
    config := cfg.(*config.Config)
    p.port = config.Server.Port
    return nil
}
```

## Bundling

### Does Orbit bundle assets?

Yes. CSS/JS bundling built-in. WASM compilation supported.

### How does scoped CSS work?

```css
[data-scope-abc123] { 
    .btn { color: blue; }
}
```

Applied to parent element:
```html
<div data-scope-abc123>...</div>
```

### WASM compilation slow?

Use caching (built-in). First compile slow, subsequent instant.

### TinyGo vs standard Go?

| | TinyGo | Standard Go |
|---|---|---|
| Size | 10-100KB | 1-2MB |
| Speed | Fast compile | Slow compile |
| Features | Limited | Full stdlib |

### Where are bundled assets?

`.galaxy/server/_assets/` (or `{outDir}/_assets/`)

## Performance

### Is Orbit fast?

- File watching: instant
- HMR broadcast: <5ms
- CSS bundling: ~1ms
- WASM (cached): <1ms
- WASM (first): 500ms-10s

### Can I improve WASM compile speed?

1. Use TinyGo
2. Caching (automatic)
3. Minimize dependencies

### Memory usage?

Minimal. ~10-50MB for typical apps.

## Deployment

### Can I deploy with Orbit?

No. Orbit is dev-only. Use standard Go builds for production.

### How do I build for production?

Framework-specific. For Galaxy: `galaxy build`

## Troubleshooting

### "Config parse error"?

Check TOML syntax. Use validator or `go run` to see error.

### "Port permission denied"?

Ports <1024 need root. Use port ≥1024.

### "WebSocket upgrade failed"?

Check proxy config. Ensure WebSocket headers forwarded.

### Compilation errors in WASM?

Check:
1. Valid Go code
2. `syscall/js` imported correctly
3. GOOS/GOARCH set (automatic in Orbit)

## Migration

### Coming from custom dev server?

See [MIGRATION_GUIDE.md](./MIGRATION_GUIDE.md)

### Coming from Air/Reflex?

Orbit provides more than file watching:
- HMR (granular updates)
- Plugin system
- Asset bundling
- Framework integration

## Contributing

### How can I contribute?

See [CONTRIBUTING.md](./CONTRIBUTING.md)

### Where do I report bugs?

GitHub issues: https://github.com/withgalaxy/orbit/issues

### Can I add features?

Yes! Submit PR with tests and docs.

## Comparison

### Orbit vs Air?

Air: Simple file watcher + restart  
Orbit: Full dev server + HMR + plugins + bundling

### Orbit vs Vite?

Similar philosophy, different targets:
- Vite: Frontend JS frameworks
- Orbit: Backend Go frameworks

### Orbit vs webpack-dev-server?

webpack: JS bundler with dev server  
Orbit: Go dev server with bundling

## Future

### Is build mode coming?

Yes, planned. Track progress in GitHub issues.

### Will there be official plugins?

Yes. MDX, PostCSS, etc. planned.

### HTTP/2 support?

Planned for future release.
