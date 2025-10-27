package bundler

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

type Bundler struct {
	OutDir  string
	DevMode bool
}

type Asset struct {
	Path    string
	Hash    string
	Content []byte
}

type CSSOptions struct {
	Scoped     bool
	ScopeID    string
	Transforms []TransformFunc
}

type JSOptions struct {
	Transforms []TransformFunc
}

type WasmOptions struct {
	UseTinyGo  bool
	Transforms []TransformFunc
}

type TransformFunc func(code, id string) (string, error)

func New(outDir string) *Bundler {
	return &Bundler{
		OutDir: outDir,
	}
}

func (b *Bundler) BundleCSS(code, id string, opts *CSSOptions) (*Asset, error) {
	if opts == nil {
		opts = &CSSOptions{}
	}

	content := code
	for _, transform := range opts.Transforms {
		transformed, err := transform(content, id)
		if err != nil {
			return nil, err
		}
		content = transformed
	}

	if opts.Scoped && opts.ScopeID != "" {
		content = scopeCSS(content, opts.ScopeID)
	}

	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))[:8]
	filename := fmt.Sprintf("styles-%s.css", hash)
	outPath := filepath.Join(b.OutDir, "_assets", filename)

	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return nil, err
	}

	if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
		return nil, err
	}

	return &Asset{
		Path:    "/_assets/" + filename,
		Hash:    hash,
		Content: []byte(content),
	}, nil
}

func (b *Bundler) BundleJS(code, id string, opts *JSOptions) (*Asset, error) {
	if opts == nil {
		opts = &JSOptions{}
	}

	content := code
	for _, transform := range opts.Transforms {
		transformed, err := transform(content, id)
		if err != nil {
			return nil, err
		}
		content = transformed
	}

	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))[:8]
	filename := fmt.Sprintf("script-%s.js", hash)
	outPath := filepath.Join(b.OutDir, "_assets", filename)

	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return nil, err
	}

	if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
		return nil, err
	}

	return &Asset{
		Path:    "/_assets/" + filename,
		Hash:    hash,
		Content: []byte(content),
	}, nil
}

func (b *Bundler) GenerateScopeID(id string) string {
	hash := sha256.Sum256([]byte(id))
	return fmt.Sprintf("%x", hash)[:6]
}

func scopeCSS(css, scopeID string) string {
	// Simple scoped CSS - prepend [data-scope-{id}] to selectors
	// More sophisticated implementation would use proper CSS parser
	return fmt.Sprintf("[data-scope-%s] { %s }", scopeID, css)
}
