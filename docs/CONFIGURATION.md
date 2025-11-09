# Configuration Reference

Complete reference for Orbit configuration options.

## Overview

Orbit uses TOML configuration files (Vite-inspired). Default file: `orbit.toml`

## Loading Config

```go
import "github.com/withgalaxy/orbit/config"

// Load from file (uses defaults if not found)
cfg, err := config.LoadConfig("orbit.toml")

// Get defaults
cfg := config.DefaultConfig()

// Save config
err := cfg.SaveConfig("orbit.toml")
```

## Complete Reference

### Root Options

```toml
root = "."           # Project root directory
base = "/"           # Base public path
publicDir = "public" # Static files directory
cacheDir = ".orbit"  # Cache directory for builds
```

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `root` | `string` | `"."` | Root directory for file resolution |
| `base` | `string` | `"/"` | Base URL path for serving |
| `publicDir` | `string` | `"public"` | Directory for static assets |
| `cacheDir` | `string` | `".orbit"` | Cache directory (WASM, bundled assets) |

**Examples:**

```toml
# Monorepo setup
root = "./packages/web"

# Subdirectory deployment
base = "/my-app/"

# Custom directories
publicDir = "static"
cacheDir = ".cache"
```

### Server Options

```toml
[server]
port = 5173
host = "localhost"
strictPort = false
open = false
cors = true

[server.headers]
X-Custom-Header = "value"
```

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `port` | `int` | `5173` | HTTP port |
| `host` | `string` | `"localhost"` | Listen host |
| `strictPort` | `bool` | `false` | Exit if port in use (vs find next available) |
| `open` | `bool` | `false` | Open browser on startup |
| `cors` | `bool` | `true` | Enable CORS headers |
| `headers` | `map[string]string` | `{}` | Custom response headers |

**Examples:**

```toml
[server]
# Bind to all interfaces
host = "0.0.0.0"
port = 3000

# Strict port (fail if in use)
strictPort = true

# Custom headers
[server.headers]
X-Frame-Options = "DENY"
X-Content-Type-Options = "nosniff"
```

### HMR Options

```toml
[hmr]
enabled = true
protocol = "ws"
host = ""           # Defaults to server.host
port = 0            # Defaults to server.port
path = "/__hmr"
```

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `enabled` | `bool` | `true` | Enable hot module replacement |
| `protocol` | `string` | `"ws"` | WebSocket protocol (`ws` or `wss`) |
| `host` | `string` | `""` | HMR host (empty = use server.host) |
| `port` | `int` | `0` | HMR port (0 = use server.port) |
| `path` | `string` | `"/__hmr"` | WebSocket endpoint path |

**Examples:**

```toml
[hmr]
# Disable HMR
enabled = false

# Secure WebSocket
protocol = "wss"

# Custom endpoint
path = "/_ws/hmr"

# Separate HMR port (advanced)
port = 5174
```

**HMR Client:**

Connects to: `ws://{hmr.host || server.host}:{hmr.port || server.port}{hmr.path}`

Default: `ws://localhost:5173/__hmr`

### Build Options

```toml
[build]
outDir = "dist"
assetsDir = "assets"
sourcemap = false
minify = true
cssCodeSplit = true
target = "es2015"
```

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `outDir` | `string` | `"dist"` | Build output directory |
| `assetsDir` | `string` | `"assets"` | Assets subdirectory in outDir |
| `sourcemap` | `bool` | `false` | Generate source maps |
| `minify` | `bool` | `true` | Minify output |
| `cssCodeSplit` | `bool` | `true` | Split CSS per module |
| `target` | `string` | `"es2015"` | JS/CSS target spec |

**Note:** Build mode not fully implemented yet (dev mode only).

**Examples:**

```toml
[build]
# Development build
sourcemap = true
minify = false

# Custom output
outDir = "public/dist"
assetsDir = "_assets"

# Production optimizations
minify = true
cssCodeSplit = true
target = "es2020"
```

### Plugin Configuration

```toml
[[plugins]]
name = "my-plugin"
enabled = true

[plugins.options]
customOption = "value"
```

**Note:** Plugin config is plugin-specific. Plugins access via `ConfigResolved()` hook.

**Example:**

```toml
[[plugins]]
name = "markdown"
enabled = true

[plugins.options]
gfm = true
breaks = true
```

Plugin accesses:

```go
func (p *MarkdownPlugin) ConfigResolved(cfg any) error {
    config := cfg.(*config.Config)
    
    for _, pluginCfg := range config.Plugins {
        if pluginCfg["name"] == "markdown" {
            opts := pluginCfg["options"].(map[string]any)
            p.gfm = opts["gfm"].(bool)
        }
    }
    return nil
}
```

### Define Values

```toml
[define]
API_URL = "https://api.example.com"
DEBUG = true
VERSION = "1.0.0"
```

Inject values at build/runtime. Usage depends on plugin implementation.

## Default Configuration

```toml
root = "."
base = "/"
publicDir = "public"
cacheDir = ".orbit"

[server]
port = 5173
host = "localhost"
strictPort = false
open = false
cors = true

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

## Example Configurations

### Development

```toml
root = "."
publicDir = "public"

[server]
port = 5173
host = "localhost"
cors = true

[hmr]
enabled = true

[build]
sourcemap = true
minify = false
```

### Production Build

```toml
root = "."
publicDir = "public"

[build]
outDir = "dist"
sourcemap = false
minify = true
cssCodeSplit = true
target = "es2020"
```

### Monorepo

```toml
root = "./apps/web"
base = "/web/"
publicDir = "../../public"
cacheDir = "../../.orbit"

[server]
port = 3000
```

### Docker Container

```toml
[server]
host = "0.0.0.0"
port = 8080
cors = true

[hmr]
# Disable in production containers
enabled = false
```

### Reverse Proxy Setup

```toml
base = "/my-app/"

[server]
port = 5173
host = "127.0.0.1"

[hmr]
path = "/my-app/__hmr"

[server.headers]
X-Forwarded-For = "$proxy_add_x_forwarded_for"
```

Nginx config:

```nginx
location /my-app/ {
    proxy_pass http://127.0.0.1:5173/;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}
```

### Multiple Environments

**orbit.dev.toml:**
```toml
[server]
port = 5173

[hmr]
enabled = true

[build]
minify = false
sourcemap = true
```

**orbit.prod.toml:**
```toml
[server]
port = 8080
host = "0.0.0.0"

[hmr]
enabled = false

[build]
minify = true
sourcemap = false
```

Load:
```go
env := os.Getenv("ENV")
cfg, _ := config.LoadConfig(fmt.Sprintf("orbit.%s.toml", env))
```

## Framework-Specific Config

Frameworks can add custom sections:

```toml
[galaxy]
srcDir = "src"
layoutsDir = "src/layouts"
componentsDir = "src/components"
```

Access in plugin:

```go
func (p *GalaxyPlugin) ConfigResolved(cfg any) error {
    config := cfg.(*config.Config)
    
    // Custom config might be in Define or plugin-specific location
    // Implementation depends on framework
    
    return nil
}
```

## Programmatic Config

```go
package main

import "github.com/withgalaxy/orbit/config"

func main() {
    cfg := config.DefaultConfig()
    
    // Override defaults
    cfg.Server.Port = 3000
    cfg.Server.Host = "0.0.0.0"
    cfg.HMR.Enabled = true
    cfg.Build.Minify = false
    
    // Save if needed
    cfg.SaveConfig("orbit.generated.toml")
}
```

## Environment Variables

Orbit doesn't directly support env vars in config, but you can preprocess:

```go
func LoadConfigWithEnv(path string) (*config.Config, error) {
    data, _ := os.ReadFile(path)
    
    // Expand env vars
    content := os.ExpandEnv(string(data))
    
    cfg := config.DefaultConfig()
    err := toml.Unmarshal([]byte(content), cfg)
    return cfg, err
}
```

Config with env vars:

```toml
[server]
port = ${PORT:-5173}
host = "${HOST:-localhost}"
```

## Validation

Config validation is minimal. Add custom validation in plugin:

```go
func (p *MyPlugin) ConfigResolved(cfg any) error {
    config := cfg.(*config.Config)
    
    if config.Server.Port < 1024 {
        return errors.New("port must be >= 1024")
    }
    
    if config.Root == "" {
        return errors.New("root is required")
    }
    
    return nil
}
```

## Config Merging

Manual merging:

```go
func MergeConfigs(base, override *config.Config) *config.Config {
    merged := *base
    
    if override.Root != "" {
        merged.Root = override.Root
    }
    if override.Server.Port != 0 {
        merged.Server.Port = override.Server.Port
    }
    // ... merge other fields
    
    return &merged
}
```

## Best Practices

### 1. Use Defaults

Only override what you need:

```toml
# ✅ Good
[server]
port = 3000

# ❌ Bad - unnecessary verbosity
root = "."
base = "/"
publicDir = "public"
cacheDir = ".orbit"
[server]
port = 3000
host = "localhost"
strictPort = false
# ...
```

### 2. Separate Environments

```
orbit.dev.toml
orbit.staging.toml
orbit.prod.toml
```

### 3. Document Custom Options

If adding framework-specific config, document it:

```toml
# Galaxy Framework Options
[galaxy]
# Source directory containing .gxc files
srcDir = "src"

# Layouts directory for page templates
layoutsDir = "src/layouts"
```

### 4. Validate Early

```go
func (p *MyPlugin) ConfigResolved(cfg any) error {
    // Validate during startup, not during requests
    return p.validateConfig(cfg)
}
```

### 5. Type-Safe Access

```go
// ✅ Good
config, ok := cfg.(*config.Config)
if !ok {
    return errors.New("invalid config type")
}

// ❌ Bad
config := cfg.(*config.Config)  // Panics if wrong type
```

## Troubleshooting

### Config not loading

Check:
1. File exists: `orbit.toml` in root
2. Valid TOML syntax
3. Permissions (readable)

```go
cfg, err := config.LoadConfig("orbit.toml")
if err != nil {
    log.Printf("Config error: %v", err)
    // Falls back to defaults
}
```

### Port in use

```toml
[server]
# Auto-find available port
strictPort = false

# Or use specific port
port = 5174
```

### CORS issues

```toml
[server]
cors = true

[server.headers]
Access-Control-Allow-Origin = "*"
Access-Control-Allow-Methods = "GET, POST, PUT, DELETE"
```

### HMR not connecting

Check:
1. `hmr.enabled = true`
2. WebSocket path matches client: `/__hmr`
3. No proxy blocking WebSocket upgrades
4. Port accessible from client

## Reference

- **Config struct:** `orbit/config/config.go`
- **Load function:** `config.LoadConfig(path)`
- **Defaults:** `config.DefaultConfig()`

---

**Next:** [HMR_PROTOCOL.md](./HMR_PROTOCOL.md) for WebSocket details  
**See also:** [PLUGIN_API.md](./PLUGIN_API.md) for plugin config access
