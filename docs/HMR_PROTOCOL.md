# HMR Protocol Specification

WebSocket protocol for hot module replacement in Orbit.

## Overview

Orbit uses WebSocket for real-time communication between dev server and browser clients. Protocol is JSON-based, bidirectional, inspired by Vite HMR.

## Connection

### WebSocket URL

```
ws://{host}:{port}{path}
```

Default: `ws://localhost:5173/__hmr`

Configured via:
```toml
[hmr]
protocol = "ws"     # or "wss" for secure
host = "localhost"  # Optional, defaults to server.host
port = 5173         # Optional, defaults to server.port
path = "/__hmr"
```

### Client Connection

```javascript
const socket = new WebSocket('ws://localhost:5173/__hmr');

socket.addEventListener('open', () => {
    console.log('[HMR] Connected');
});

socket.addEventListener('message', (event) => {
    const message = JSON.parse(event.data);
    handleHMRMessage(message);
});

socket.addEventListener('close', () => {
    console.log('[HMR] Disconnected');
    // Reconnect after delay
});

socket.addEventListener('error', (error) => {
    console.error('[HMR] Error:', error);
});
```

### Server Endpoint

```go
import "github.com/withgalaxy/orbit/hmr"

hmrServer := hmr.NewServer()
hmrServer.Start()

http.HandleFunc("/__hmr", hmrServer.HandleWebSocket)
```

## Message Format

All messages are JSON objects:

```json
{
    "type": "message-type",
    "path": "optional-file-path",
    "content": "optional-content",
    "hash": "optional-hash",
    "message": "optional-message",
    "stack": "optional-stack-trace",
    "moduleId": "optional-module-id",
    "metadata": {}
}
```

## Message Types

### 1. connect

**Direction:** Server → Client  
**When:** Client connects (optional greeting)  
**Purpose:** Confirm connection established

```json
{
    "type": "connect"
}
```

**Client handling:**
```javascript
if (message.type === 'connect') {
    console.log('[HMR] Connection established');
}
```

### 2. reload

**Direction:** Server → Client  
**When:** File changes that require full page reload  
**Purpose:** Trigger full page refresh

```json
{
    "type": "reload"
}
```

**Server usage:**
```go
hmrServer.BroadcastReload()
```

**Client handling:**
```javascript
if (message.type === 'reload') {
    console.log('[HMR] Full reload');
    location.reload();
}
```

**Triggers:**
- Config file changes
- Route structure changes
- Non-hot-updatable files
- Build errors recovered

### 3. style-update

**Direction:** Server → Client  
**When:** CSS file changes  
**Purpose:** Hot-swap styles without reload

```json
{
    "type": "style-update",
    "path": "/_assets/styles-a3f2b1c8.css",
    "content": ".btn { color: blue; }",
    "hash": "a3f2b1c8"
}
```

**Server usage:**
```go
content, _ := os.ReadFile("styles.css")
hash := computeHash(content)
hmrServer.BroadcastStyleUpdate(
    "/_assets/styles.css",
    string(content),
    hash,
)
```

**Client handling:**
```javascript
if (message.type === 'style-update') {
    // Find existing <link> or <style> tag
    const existing = document.querySelector(
        `link[href*="${message.path}"]`
    );
    
    if (existing) {
        // Update href with new hash for cache bust
        const newPath = message.path.replace(
            /styles-[a-f0-9]+\.css/,
            `styles-${message.hash}.css`
        );
        existing.href = newPath;
    } else {
        // Inject new style tag
        const style = document.createElement('style');
        style.textContent = message.content;
        document.head.appendChild(style);
    }
    
    console.log('[HMR] Style updated:', message.path);
}
```

### 4. script-reload

**Direction:** Server → Client  
**When:** JavaScript file changes  
**Purpose:** Reload specific JS module

```json
{
    "type": "script-reload",
    "path": "/src/utils.js"
}
```

**Server usage:**
```go
hmrServer.BroadcastScriptReload("/src/utils.js")
```

**Client handling:**
```javascript
if (message.type === 'script-reload') {
    // For ES modules
    import(message.path + '?t=' + Date.now())
        .then(module => {
            console.log('[HMR] Script reloaded:', message.path);
            // Replace old module exports
        });
    
    // For classic scripts
    const scripts = document.querySelectorAll(`script[src="${message.path}"]`);
    scripts.forEach(script => {
        const newScript = document.createElement('script');
        newScript.src = message.path + '?t=' + Date.now();
        script.replaceWith(newScript);
    });
}
```

### 5. template-update

**Direction:** Server → Client  
**When:** Server-side template changes (e.g., `.gxc` files)  
**Purpose:** Reload page content without full refresh

```json
{
    "type": "template-update",
    "path": "/src/pages/index.gxc"
}
```

**Server usage:**
```go
hmrServer.BroadcastTemplateUpdate("/src/pages/index.gxc")
```

**Client handling:**
```javascript
if (message.type === 'template-update') {
    // Fetch updated HTML
    fetch(location.pathname)
        .then(res => res.text())
        .then(html => {
            // Smart DOM diffing (optional)
            const parser = new DOMParser();
            const newDoc = parser.parseFromString(html, 'text/html');
            
            // Replace body (preserve scroll position)
            const scrollY = window.scrollY;
            document.body.innerHTML = newDoc.body.innerHTML;
            window.scrollTo(0, scrollY);
            
            console.log('[HMR] Template updated');
        });
}
```

### 6. wasm-reload

**Direction:** Server → Client  
**When:** WASM module recompiled  
**Purpose:** Hot-swap WASM module

```json
{
    "type": "wasm-reload",
    "path": "/_assets/script-b4d3f8a2.wasm",
    "hash": "b4d3f8a2",
    "moduleId": "myModule"
}
```

**Server usage:**
```go
hmrServer.BroadcastWasmReload(
    "/_assets/script.wasm",
    "b4d3f8a2",
    "myModule",
)
```

**Client handling:**
```javascript
if (message.type === 'wasm-reload') {
    // Fetch new WASM
    fetch(message.path + '?t=' + Date.now())
        .then(res => res.arrayBuffer())
        .then(bytes => WebAssembly.instantiate(bytes))
        .then(({ instance }) => {
            // Replace old module
            window[message.moduleId] = instance.exports;
            console.log('[HMR] WASM reloaded:', message.moduleId);
        });
}
```

### 7. component-update

**Direction:** Server → Client  
**When:** Component file changes  
**Purpose:** Granular component HMR with dependency tracking

```json
{
    "type": "component-update",
    "path": "/src/components/Button.gxc",
    "metadata": {
        "componentName": "Button",
        "affectedPages": ["/src/pages/index.gxc"]
    }
}
```

**Server usage:**
```go
hmrServer.BroadcastComponentUpdate(
    "/src/components/Button.gxc",
    "Button",
)
```

**Client handling:**
```javascript
if (message.type === 'component-update') {
    const { componentName, affectedPages } = message.metadata;
    
    // Re-render components
    const components = document.querySelectorAll(`[data-component="${componentName}"]`);
    components.forEach(el => {
        // Fetch updated component HTML
        // Replace innerHTML while preserving state
    });
    
    console.log(`[HMR] Component updated: ${componentName}`);
}
```

### 8. error

**Direction:** Server → Client  
**When:** Build/compile errors occur  
**Purpose:** Display error overlay

```json
{
    "type": "error",
    "message": "Syntax error in Button.gxc",
    "stack": "Error: Unexpected token...\n  at line 42..."
}
```

**Server usage:**
```go
hmrServer.BroadcastError(
    "Syntax error in Button.gxc",
    "Error: Unexpected token...\n  at line 42...",
)
```

**Client handling:**
```javascript
if (message.type === 'error') {
    // Show error overlay
    const overlay = document.createElement('div');
    overlay.className = 'hmr-error-overlay';
    overlay.innerHTML = `
        <div class="error-content">
            <h1>Build Error</h1>
            <pre>${message.message}</pre>
            <pre class="stack">${message.stack}</pre>
        </div>
    `;
    document.body.appendChild(overlay);
    
    console.error('[HMR] Build error:', message.message);
}
```

## Complete Client Implementation

```javascript
class HMRClient {
    constructor(url = 'ws://localhost:5173/__hmr') {
        this.url = url;
        this.socket = null;
        this.reconnectDelay = 1000;
        this.maxReconnectDelay = 30000;
        this.connect();
    }
    
    connect() {
        this.socket = new WebSocket(this.url);
        
        this.socket.addEventListener('open', () => {
            console.log('[HMR] Connected');
            this.reconnectDelay = 1000;
        });
        
        this.socket.addEventListener('message', (event) => {
            const message = JSON.parse(event.data);
            this.handleMessage(message);
        });
        
        this.socket.addEventListener('close', () => {
            console.log('[HMR] Disconnected, reconnecting...');
            setTimeout(() => this.connect(), this.reconnectDelay);
            this.reconnectDelay = Math.min(
                this.reconnectDelay * 2,
                this.maxReconnectDelay
            );
        });
        
        this.socket.addEventListener('error', (error) => {
            console.error('[HMR] Error:', error);
        });
    }
    
    handleMessage(message) {
        switch (message.type) {
            case 'connect':
                break;
                
            case 'reload':
                this.handleReload();
                break;
                
            case 'style-update':
                this.handleStyleUpdate(message);
                break;
                
            case 'script-reload':
                this.handleScriptReload(message);
                break;
                
            case 'template-update':
                this.handleTemplateUpdate(message);
                break;
                
            case 'wasm-reload':
                this.handleWasmReload(message);
                break;
                
            case 'component-update':
                this.handleComponentUpdate(message);
                break;
                
            case 'error':
                this.handleError(message);
                break;
                
            default:
                console.warn('[HMR] Unknown message type:', message.type);
        }
    }
    
    handleReload() {
        console.log('[HMR] Reloading page');
        location.reload();
    }
    
    handleStyleUpdate(message) {
        const existing = document.querySelector(
            `link[href*="${message.path.replace(/\?.*/, '')}"]`
        );
        
        if (existing) {
            const newHref = message.path + '?t=' + Date.now();
            existing.href = newHref;
        } else {
            const style = document.createElement('style');
            style.textContent = message.content;
            document.head.appendChild(style);
        }
        
        console.log('[HMR] Style updated:', message.path);
    }
    
    handleScriptReload(message) {
        const newSrc = message.path + '?t=' + Date.now();
        
        // ES modules
        if (window.esModules) {
            import(newSrc).then(() => {
                console.log('[HMR] Module reloaded:', message.path);
            });
            return;
        }
        
        // Classic scripts
        const scripts = document.querySelectorAll(
            `script[src^="${message.path}"]`
        );
        scripts.forEach(script => {
            const newScript = document.createElement('script');
            newScript.src = newSrc;
            script.replaceWith(newScript);
        });
    }
    
    handleTemplateUpdate(message) {
        fetch(location.pathname)
            .then(res => res.text())
            .then(html => {
                const parser = new DOMParser();
                const newDoc = parser.parseFromString(html, 'text/html');
                
                // Preserve scroll
                const scrollY = window.scrollY;
                document.body.innerHTML = newDoc.body.innerHTML;
                window.scrollTo(0, scrollY);
                
                console.log('[HMR] Template updated');
            });
    }
    
    handleWasmReload(message) {
        fetch(message.path + '?t=' + Date.now())
            .then(res => res.arrayBuffer())
            .then(bytes => WebAssembly.instantiate(bytes))
            .then(({ instance }) => {
                window[message.moduleId] = instance.exports;
                console.log('[HMR] WASM reloaded:', message.moduleId);
            });
    }
    
    handleComponentUpdate(message) {
        console.log('[HMR] Component updated:', message.path);
        // Framework-specific component re-rendering
    }
    
    handleError(message) {
        this.clearErrorOverlay();
        
        const overlay = document.createElement('div');
        overlay.id = 'hmr-error-overlay';
        overlay.style.cssText = `
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: rgba(0, 0, 0, 0.9);
            color: #fff;
            font-family: monospace;
            padding: 20px;
            overflow: auto;
            z-index: 999999;
        `;
        
        overlay.innerHTML = `
            <h1 style="color: #ff5555;">Build Error</h1>
            <pre>${message.message}</pre>
            <pre style="color: #888;">${message.stack}</pre>
            <button onclick="location.reload()">Reload</button>
        `;
        
        document.body.appendChild(overlay);
        console.error('[HMR] Error:', message.message);
    }
    
    clearErrorOverlay() {
        const overlay = document.getElementById('hmr-error-overlay');
        if (overlay) {
            overlay.remove();
        }
    }
}

// Initialize
if (import.meta.hot || window.HMR_ENABLED) {
    new HMRClient();
}
```

## Server Implementation

```go
package main

import (
    "github.com/withgalaxy/orbit/hmr"
)

hmrServer := hmr.NewServer()
hmrServer.Start()

// Broadcast examples
hmrServer.BroadcastReload()
hmrServer.BroadcastStyleUpdate(path, content, hash)
hmrServer.BroadcastScriptReload(path)
hmrServer.BroadcastTemplateUpdate(path)
hmrServer.BroadcastWasmReload(path, hash, moduleId)
hmrServer.BroadcastComponentUpdate(path, name)
hmrServer.BroadcastError(message, stack)
```

## Best Practices

### 1. Reconnect on disconnect

```javascript
socket.addEventListener('close', () => {
    setTimeout(reconnect, 1000);
});
```

### 2. Cache bust with timestamps

```javascript
const url = path + '?t=' + Date.now();
```

### 3. Preserve state during updates

```javascript
// Save form data, scroll position, etc
const state = saveState();
applyUpdate();
restoreState(state);
```

### 4. Clear error overlay on fix

```javascript
if (message.type !== 'error') {
    clearErrorOverlay();
}
```

### 5. Debounce rapid updates

```javascript
let updateTimer;
if (message.type === 'style-update') {
    clearTimeout(updateTimer);
    updateTimer = setTimeout(() => applyStyleUpdate(message), 50);
}
```

## Security

### Production

Disable HMR in production:

```toml
[hmr]
enabled = false
```

### HTTPS

Use `wss://` for secure connections:

```toml
[hmr]
protocol = "wss"
```

### CORS

WebSocket respects CORS. Configure:

```toml
[server]
cors = true
```

Server implementation:

```go
upgrader := websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true  // Or check r.Header.Get("Origin")
    },
}
```

---

**See also:**
- [ARCHITECTURE.md](./ARCHITECTURE.md) for HMR flow diagrams
- [PLUGIN_API.md](./PLUGIN_API.md) for HandleHotUpdate hook
