# Bundler Guide

Asset bundling system in Orbit for CSS, JS, and WASM.

## Overview

Orbit bundler provides:
- CSS bundling with scoped styles
- JS bundling with transforms
- WASM compilation (Go → WASM)
- Content-based hashing
- Transform pipeline
- Caching

## Bundler API

```go
import "github.com/withgalaxy/orbit/bundler"

b := bundler.New("./galaxy/server")

// CSS
asset, err := b.BundleCSS(cssCode, "component.css", &bundler.CSSOptions{
    Scoped:  true,
    ScopeID: "abc123",
})

// JS
asset, err := b.BundleJS(jsCode, "script.js", nil)
```

## CSS Bundling

### Basic Usage

```go
css := `
.button {
    background: blue;
    color: white;
}
`

asset, err := bundler.BundleCSS(css, "button.css", nil)
// asset.Path  = "/_assets/styles-a3f2b1c8.css"
// asset.Hash  = "a3f2b1c8"
```

### Scoped Styles

```go
opts := &bundler.CSSOptions{
    Scoped:  true,
    ScopeID: bundler.GenerateScopeID("Button.gxc"),
}

asset, err := bundler.BundleCSS(css, "button.css", opts)
```

Output:
```css
[data-scope-abc123] { 
    .button {
        background: blue;
        color: white;
    }
}
```

HTML:
```html
<div data-scope-abc123>
    <button class="button">Click</button>
</div>
```

### Transform Pipeline

```go
opts := &bundler.CSSOptions{
    Transforms: []bundler.TransformFunc{
        autoprefixer,
        minify,
    },
}
```

Custom transform:
```go
func autoprefixer(code, id string) (string, error) {
    // Add vendor prefixes
    return addPrefixes(code), nil
}

func minify(code, id string) (string, error) {
    // Remove whitespace, comments
    return strings.ReplaceAll(code, "\n", ""), nil
}
```

## JS Bundling

```go
js := `
export function hello() {
    console.log('Hello');
}
`

asset, err := bundler.BundleJS(js, "utils.js", &bundler.JSOptions{
    Transforms: []bundler.TransformFunc{
        babel,
        minify,
    },
})
```

## WASM Compilation

### Compiler Setup

```go
import "github.com/withgalaxy/orbit/wasm"

compiler := wasm.NewCompiler("/tmp/orbit", ".orbit/cache")
```

### Basic Compilation

```go
goCode := `
package main

import "syscall/js"

func main() {
    js.Global().Set("hello", js.FuncOf(func(this js.Value, args []js.Value) any {
        return "Hello from Go!"
    }))
    select {}
}
`

module, err := compiler.Compile(goCode, "script.go", nil)
// module.WasmPath = ".orbit/cache/script-b4d3f8a2.wasm"
// module.Hash     = "b4d3f8a2"
```

### TinyGo Support

```go
opts := &wasm.CompileOptions{
    UseTinyGo: true,
}

module, err := compiler.Compile(goCode, "script.go", opts)
```

**TinyGo vs Standard Go:**

| | TinyGo | Standard Go |
|---|---|---|
| Binary size | 10-100KB | 1-2MB |
| Compile time | Fast | Slower |
| Features | Limited stdlib | Full stdlib |
| Use case | Simple scripts | Complex apps |

### Module Dependencies

```go
goCode := `
package main

import (
    "github.com/myorg/mylib"
)

func main() {
    mylib.Run()
}
`

opts := &wasm.CompileOptions{
    ModuleName:    "github.com/myorg/mylib",
    ModuleVersion: "v1.0.0",
    ModulePath:    "/absolute/path/to/mylib",
}

module, err := compiler.Compile(goCode, "script.go", opts)
```

Generates `go.mod`:
```go
module wasmscript

go 1.21

require github.com/myorg/mylib v1.0.0

replace github.com/myorg/mylib => /absolute/path/to/mylib
```

### Caching

WASM compilation is cached by content hash:

```
.orbit/cache/
  script-b4d3f8a2.wasm  ← Cached
  script-c5e7d9f1.wasm
```

Cache hit → instant return  
Cache miss → compile + cache

## Asset Struct

```go
type Asset struct {
    Path    string  // Public URL: "/_assets/styles-abc123.css"
    Hash    string  // Content hash: "abc123"
    Content []byte  // Bundled content
}
```

Usage:
```go
// Inject into HTML
html := fmt.Sprintf(`
<link rel="stylesheet" href="%s">
`, asset.Path)
```

## Hash Generation

Content-based SHA256:

```go
hash := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))[:8]
// "a3f2b1c8"
```

**Benefits:**
- Cache busting: hash changes → browser fetches new file
- Deterministic: same content → same hash
- Short: 8 chars sufficient for uniqueness

## File Output

```
.galaxy/server/
  _assets/
    styles-a3f2b1c8.css
    styles-e6a5e87f.css
    script-b4d3f8a2.js
  wasm_exec.js
```

Dev server serves from `.galaxy/server/` first.

## Integration Example

```go
package main

import (
    "github.com/withgalaxy/orbit/bundler"
    "github.com/withgalaxy/orbit/wasm"
)

type AssetProcessor struct {
    bundler  *bundler.Bundler
    compiler *wasm.Compiler
}

func (p *AssetProcessor) ProcessComponent(component *Component) (*ProcessedComponent, error) {
    var assets []string
    
    // Bundle CSS
    if component.CSS != "" {
        scopeID := bundler.GenerateScopeID(component.Path)
        asset, err := p.bundler.BundleCSS(component.CSS, component.Path, &bundler.CSSOptions{
            Scoped:  true,
            ScopeID: scopeID,
        })
        if err != nil {
            return nil, err
        }
        assets = append(assets, asset.Path)
        component.ScopeID = scopeID
    }
    
    // Bundle JS
    if component.JS != "" {
        asset, err := p.bundler.BundleJS(component.JS, component.Path, nil)
        if err != nil {
            return nil, err
        }
        assets = append(assets, asset.Path)
    }
    
    // Compile WASM
    if component.WASM != "" {
        module, err := p.compiler.Compile(component.WASM, component.Path, nil)
        if err != nil {
            return nil, err
        }
        assets = append(assets, module.WasmPath)
    }
    
    return &ProcessedComponent{
        HTML:   component.HTML,
        Assets: assets,
    }, nil
}
```

## Transform Examples

### CSS Autoprefixer

```go
func autoprefixer(code, id string) (string, error) {
    prefixes := map[string][]string{
        "display: flex":        {"display: -webkit-flex", "display: flex"},
        "user-select: none":    {"-webkit-user-select: none", "user-select: none"},
    }
    
    result := code
    for prop, replacements := range prefixes {
        if strings.Contains(code, prop) {
            result = strings.ReplaceAll(result, prop, strings.Join(replacements, "; "))
        }
    }
    
    return result, nil
}
```

### CSS Minifier

```go
func minify(code, id string) (string, error) {
    // Remove comments
    re := regexp.MustCompile(`/\*.*?\*/`)
    code = re.ReplaceAllString(code, "")
    
    // Remove whitespace
    code = regexp.MustCompile(`\s+`).ReplaceAllString(code, " ")
    
    // Remove space around braces
    code = strings.ReplaceAll(code, " {", "{")
    code = strings.ReplaceAll(code, "} ", "}")
    
    return code, nil
}
```

### JS Babel Transform

```go
func babel(code, id string) (string, error) {
    // Transpile ES6+ → ES5
    // (Requires CGo bindings to Babel or external process)
    
    cmd := exec.Command("npx", "babel", "--presets=@babel/preset-env")
    cmd.Stdin = strings.NewReader(code)
    output, err := cmd.Output()
    return string(output), err
}
```

## Performance

### CSS Bundling
- Simple scoping: ~1ms
- With transforms: ~5-50ms depending on complexity

### JS Bundling
- Basic bundling: ~1ms
- With Babel: ~100-500ms

### WASM Compilation
- **TinyGo:** 500ms-2s
- **Standard Go:** 2s-10s
- **Cached:** <1ms

**Recommendation:** Always use caching for WASM.

## Best Practices

### 1. Use Scoped CSS

```go
// ✅ Good
BundleCSS(css, id, &CSSOptions{
    Scoped: true,
    ScopeID: GenerateScopeID(componentPath),
})

// ❌ Bad - global styles can conflict
BundleCSS(css, id, nil)
```

### 2. Cache Aggressively

WASM compilation is slow. Always cache:

```go
// ✅ Good - caching built-in
compiler := wasm.NewCompiler(tempDir, cacheDir)

// ❌ Bad - no cache dir
compiler := wasm.NewCompiler(tempDir, "")
```

### 3. Transform Order Matters

```go
// ✅ Good - autoprefixer before minify
Transforms: []TransformFunc{
    autoprefixer,
    minify,
}

// ❌ Bad - minify removes context for autoprefixer
Transforms: []TransformFunc{
    minify,
    autoprefixer,
}
```

### 4. Error Handling

```go
asset, err := bundler.BundleCSS(css, id, opts)
if err != nil {
    // Don't fail silently
    hmr.BroadcastError(err.Error(), "")
    return nil, err
}
```

### 5. Clean Old Assets

```go
// Periodically clean unused hashed assets
func cleanOldAssets(assetsDir string, maxAge time.Duration) {
    filepath.Walk(assetsDir, func(path string, info os.FileInfo, err error) error {
        if time.Since(info.ModTime()) > maxAge {
            os.Remove(path)
        }
        return nil
    })
}
```

## Troubleshooting

### WASM Compilation Fails

**TinyGo not found:**
```
Error: tinygo command not found
```

Solution: Set `UseTinyGo: false` or install TinyGo.

**Module errors:**
```
Error: no required module provides package "X"
```

Solution: Provide `ModulePath` in options or use `go.mod`.

### CSS Scoping Not Working

Check:
1. `Scoped: true` in options
2. ScopeID generated and applied to HTML
3. `data-scope-{id}` attribute on parent element

### Asset Not Found

Check:
1. Asset written to correct directory
2. Dev server serving from that directory
3. Path in HTML matches `asset.Path`

---

**See also:**
- [PLUGIN_API.md](./PLUGIN_API.md) for integrating bundler in plugins
- [ARCHITECTURE.md](./ARCHITECTURE.md) for bundler flow diagrams
