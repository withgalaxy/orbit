# Examples

Complete working examples for Orbit.

## Basic Dev Server

Minimal setup:

```go
package main

import (
    "log"
    "github.com/withgalaxy/orbit/config"
    "github.com/withgalaxy/orbit/dev_server"
)

func main() {
    cfg := config.DefaultConfig()
    cfg.Server.Port = 5173
    
    srv, err := dev_server.New(cfg)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Fatal(srv.Start())
}
```

Run: `go run main.go`  
Visit: `http://localhost:5173`

## Markdown Plugin

Transform `.md` files to HTML:

```go
package main

import (
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    
    "github.com/withgalaxy/orbit/config"
    "github.com/withgalaxy/orbit/dev_server"
    "github.com/withgalaxy/orbit/plugin"
    "github.com/russross/blackfriday/v2"
)

type MarkdownPlugin struct {
    plugin.BasePlugin
    rootDir string
}

func (p *MarkdownPlugin) Name() string {
    return "markdown"
}

func (p *MarkdownPlugin) ConfigResolved(cfg any) error {
    config := cfg.(*config.Config)
    p.rootDir = config.Root
    return nil
}

func (p *MarkdownPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if !strings.HasSuffix(id, ".md") {
        return nil, nil
    }
    
    html := blackfriday.Run([]byte(code))
    
    wrapped := `<!DOCTYPE html>
<html>
<head><title>Markdown</title></head>
<body>
    <article>` + string(html) + `</article>
    <script src="/__hmr/client.js"></script>
</body>
</html>`
    
    return &plugin.TransformResult{Code: wrapped}, nil
}

func (p *MarkdownPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if strings.HasSuffix(r.URL.Path, ".md") || r.URL.Path == "/" {
                p.serveMD(w, r)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

func (p *MarkdownPlugin) serveMD(w http.ResponseWriter, r *http.Request) {
    path := r.URL.Path
    if path == "/" {
        path = "/index.md"
    }
    
    fullPath := filepath.Join(p.rootDir, path)
    content, err := os.ReadFile(fullPath)
    if err != nil {
        http.Error(w, "Not found", 404)
        return
    }
    
    result, _ := p.Transform(string(content), fullPath)
    
    w.Header().Set("Content-Type", "text/html")
    w.Write([]byte(result.Code))
}

func main() {
    cfg := config.DefaultConfig()
    srv, _ := dev_server.New(cfg)
    
    mdPlugin := &MarkdownPlugin{}
    srv.Use(mdPlugin)
    srv.Plugins.AddMiddleware(mdPlugin.Middleware())
    
    log.Fatal(srv.Start())
}
```

Create `index.md`:
```markdown
# Hello Orbit

This is **markdown** being served with hot reload!
```

## Static Site with Routing

```go
package main

import (
    "log"
    "net/http"
    "path/filepath"
    "strings"
    
    "github.com/withgalaxy/orbit/config"
    "github.com/withgalaxy/orbit/dev_server"
    "github.com/withgalaxy/orbit/plugin"
)

type RouterPlugin struct {
    plugin.BasePlugin
    routes map[string]http.HandlerFunc
}

func (p *RouterPlugin) Name() string {
    return "router"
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

func main() {
    cfg := config.DefaultConfig()
    srv, _ := dev_server.New(cfg)
    
    router := &RouterPlugin{
        routes: map[string]http.HandlerFunc{
            "/": func(w http.ResponseWriter, r *http.Request) {
                w.Write([]byte("<h1>Home</h1>"))
            },
            "/about": func(w http.ResponseWriter, r *http.Request) {
                w.Write([]byte("<h1>About</h1>"))
            },
        },
    }
    
    srv.Use(router)
    srv.Plugins.AddMiddleware(router.Middleware())
    
    log.Fatal(srv.Start())
}
```

## Component Framework

Full framework integration:

```go
package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    
    "github.com/withgalaxy/orbit/bundler"
    "github.com/withgalaxy/orbit/config"
    "github.com/withgalaxy/orbit/dev_server"
    "github.com/withgalaxy/orbit/hmr"
    "github.com/withgalaxy/orbit/plugin"
)

type Component struct {
    HTML  string
    CSS   string
    JS    string
    Path  string
}

type FrameworkPlugin struct {
    plugin.BasePlugin
    bundler *bundler.Bundler
    hmr     *hmr.Server
    tracker *hmr.ComponentTracker
}

func (p *FrameworkPlugin) Name() string {
    return "framework"
}

func (p *FrameworkPlugin) ConfigureServer(srv any) error {
    server := srv.(*dev_server.Server)
    p.hmr = server.HMR
    p.bundler = bundler.New("./.orbit")
    p.tracker = hmr.NewComponentTracker()
    return nil
}

func (p *FrameworkPlugin) Transform(code, id string) (*plugin.TransformResult, error) {
    if !strings.HasSuffix(id, ".component") {
        return nil, nil
    }
    
    comp := p.parseComponent(code)
    comp.Path = id
    
    html := p.renderComponent(comp)
    return &plugin.TransformResult{Code: html}, nil
}

func (p *FrameworkPlugin) parseComponent(code string) *Component {
    return &Component{
        HTML: extractSection(code, "template"),
        CSS:  extractSection(code, "style"),
        JS:   extractSection(code, "script"),
    }
}

func (p *FrameworkPlugin) renderComponent(comp *Component) string {
    var assets []string
    
    if comp.CSS != "" {
        scopeID := p.bundler.GenerateScopeID(comp.Path)
        asset, _ := p.bundler.BundleCSS(comp.CSS, comp.Path, &bundler.CSSOptions{
            Scoped:  true,
            ScopeID: scopeID,
        })
        assets = append(assets, fmt.Sprintf(`<link rel="stylesheet" href="%s">`, asset.Path))
        comp.HTML = fmt.Sprintf(`<div data-scope-%s>%s</div>`, scopeID, comp.HTML)
    }
    
    if comp.JS != "" {
        asset, _ := p.bundler.BundleJS(comp.JS, comp.Path, nil)
        assets = append(assets, fmt.Sprintf(`<script src="%s"></script>`, asset.Path))
    }
    
    return strings.Join(assets, "\n") + "\n" + comp.HTML
}

func (p *FrameworkPlugin) HandleHotUpdate(file string) ([]string, error) {
    if strings.HasSuffix(file, ".component") {
        affected := p.tracker.GetAffectedPages(file)
        if len(affected) > 0 {
            p.hmr.BroadcastComponentUpdate(file, filepath.Base(file))
        } else {
            p.hmr.BroadcastReload()
        }
    }
    return nil, nil
}

func (p *FrameworkPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if strings.HasSuffix(r.URL.Path, ".component") {
                p.serveComponent(w, r)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

func (p *FrameworkPlugin) serveComponent(w http.ResponseWriter, r *http.Request) {
    path := filepath.Join(".", r.URL.Path)
    content, err := os.ReadFile(path)
    if err != nil {
        http.Error(w, "Not found", 404)
        return
    }
    
    result, _ := p.Transform(string(content), path)
    
    w.Header().Set("Content-Type", "text/html")
    w.Write([]byte(result.Code))
}

func extractSection(code, tag string) string {
    start := fmt.Sprintf("<%s>", tag)
    end := fmt.Sprintf("</%s>", tag)
    
    startIdx := strings.Index(code, start)
    endIdx := strings.Index(code, end)
    
    if startIdx == -1 || endIdx == -1 {
        return ""
    }
    
    return code[startIdx+len(start) : endIdx]
}

func main() {
    cfg := config.DefaultConfig()
    srv, _ := dev_server.New(cfg)
    
    framework := &FrameworkPlugin{}
    srv.Use(framework)
    srv.Plugins.AddMiddleware(framework.Middleware())
    
    log.Fatal(srv.Start())
}
```

Create `Button.component`:
```html
<template>
    <button class="btn">Click me</button>
</template>

<style>
.btn {
    background: blue;
    color: white;
    padding: 10px 20px;
}
</style>

<script>
console.log('Button loaded');
</script>
```

## Multiple Middleware

```go
func logger(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

func auth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" {
            http.Error(w, "Unauthorized", 401)
            return
        }
        next.ServeHTTP(w, r)
    })
}

func main() {
    cfg := config.DefaultConfig()
    srv, _ := dev_server.New(cfg)
    
    srv.Plugins.AddMiddleware(logger)
    srv.Plugins.AddMiddleware(auth)
    
    log.Fatal(srv.Start())
}
```

## Custom HMR Behavior

```go
type SmartHMRPlugin struct {
    plugin.BasePlugin
    hmr *hmr.Server
}

func (p *SmartHMRPlugin) ConfigureServer(srv any) error {
    server := srv.(*dev_server.Server)
    p.hmr = server.HMR
    return nil
}

func (p *SmartHMRPlugin) HandleHotUpdate(file string) ([]string, error) {
    switch {
    case strings.HasSuffix(file, ".css"):
        content, _ := os.ReadFile(file)
        hash := computeHash(content)
        p.hmr.BroadcastStyleUpdate(file, string(content), hash)
        
    case strings.HasSuffix(file, ".js"):
        p.hmr.BroadcastScriptReload(file)
        
    case strings.HasSuffix(file, ".html"):
        p.hmr.BroadcastTemplateUpdate(file)
        
    case strings.HasSuffix(file, "config.toml"):
        log.Println("Config changed, full reload required")
        p.hmr.BroadcastReload()
        
    default:
        p.hmr.BroadcastReload()
    }
    
    return nil, nil
}
```

## With Config File

`orbit.toml`:
```toml
root = "."
publicDir = "static"

[server]
port = 3000
host = "localhost"

[hmr]
enabled = true
```

`main.go`:
```go
func main() {
    cfg, err := config.LoadConfig("orbit.toml")
    if err != nil {
        log.Fatal(err)
    }
    
    srv, err := dev_server.New(cfg)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Fatal(srv.Start())
}
```

## API Server

```go
type APIPlugin struct {
    plugin.BasePlugin
}

func (p *APIPlugin) Middleware() plugin.Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if strings.HasPrefix(r.URL.Path, "/api/") {
                p.handleAPI(w, r)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

func (p *APIPlugin) handleAPI(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    switch r.URL.Path {
    case "/api/hello":
        w.Write([]byte(`{"message": "Hello"}`))
    case "/api/time":
        w.Write([]byte(fmt.Sprintf(`{"time": "%s"}`, time.Now())))
    default:
        w.WriteHeader(404)
        w.Write([]byte(`{"error": "Not found"}`))
    }
}
```

---

See [Galaxy plugin](https://github.com/withgalaxy/galaxy/tree/main/pkg/orbit) for production reference.
