# Contributing to Orbit

## Development Setup

### Prerequisites

- Go 1.21+
- Git
- (Optional) TinyGo for WASM compilation

### Clone & Build

```bash
git clone https://github.com/withgalaxy/orbit.git
cd orbit
go mod download
go build ./...
```

### Run Tests

```bash
go test ./...
go test -cover ./...
```

## Code Guidelines

### Go Style

- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` for formatting
- Run `go vet` before committing

### Naming

- Exported: `PascalCase`
- Unexported: `camelCase`
- Interfaces: `Interface` (e.g., `Plugin`)
- Errors: `ErrPrefix` (e.g., `ErrConfigNotFound`)

### Comments

- Package-level godoc for all packages
- Exported functions/types must have comments
- Comments start with name: `// Plugin represents...`

### Error Handling

```go
// ✅ Good
if err != nil {
    return fmt.Errorf("load config: %w", err)
}

// ❌ Bad
if err != nil {
    return err  // Loses context
}
```

## Testing

- Write tests for new features
- Maintain >80% coverage
- Use table-driven tests where applicable
- Add testdata files for fixtures

```go
func TestFeature(t *testing.T) {
    tests := []struct {
        name string
        input string
        want string
    }{
        {"case1", "input1", "output1"},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Feature(tt.input)
            if got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
```

## Commit Messages

Format: `type: description`

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `refactor`: Code refactoring
- `test`: Test changes
- `chore`: Build/tooling

Examples:
```
feat: add HTTP/2 support to dev server
fix: resolve WebSocket connection leak in HMR
docs: update plugin API examples
refactor: simplify bundler transform pipeline
```

## Pull Request Process

1. **Fork & Branch**
   ```bash
   git checkout -b feat/my-feature
   ```

2. **Make Changes**
   - Write code
   - Add tests
   - Update docs if needed

3. **Test**
   ```bash
   go test ./...
   go vet ./...
   ```

4. **Commit**
   ```bash
   git add .
   git commit -m "feat: add my feature"
   ```

5. **Push**
   ```bash
   git push origin feat/my-feature
   ```

6. **Open PR**
   - Clear title/description
   - Link related issues
   - Wait for review

## Project Structure

```
orbit/
├── config/          # Configuration
├── dev_server/      # HTTP dev server
├── hmr/             # HMR WebSocket
├── plugin/          # Plugin system
├── bundler/         # Asset bundling
├── wasm/            # WASM compilation
├── docs/            # Documentation
└── README.md
```

## Roadmap

Priority features:
- [ ] Build mode (static site generation)
- [ ] HTTP/2 support
- [ ] Module graph for HMR
- [ ] Plugin API v2
- [ ] Performance optimizations

See GitHub issues for details.

## Getting Help

- GitHub Discussions: Q&A
- GitHub Issues: Bug reports
- PR comments: Code review

## License

MIT - see LICENSE file
