package plugin

import (
	"net/http"
)

type ResolveIdResult struct {
	ID          string
	External    bool
	SideEffects bool
}

type LoadResult struct {
	Code string
	Map  string
}

type TransformResult struct {
	Code string
	Map  string
}

type Plugin interface {
	Name() string
	ConfigResolved(config any) error
	ResolveId(source string, importer string) (*ResolveIdResult, error)
	Load(id string) (*LoadResult, error)
	Transform(code string, id string) (*TransformResult, error)
	ConfigureServer(server any) error
	HandleHotUpdate(file string) ([]string, error)
}

type BasePlugin struct{}

func (p *BasePlugin) Name() string                    { return "base" }
func (p *BasePlugin) ConfigResolved(config any) error { return nil }
func (p *BasePlugin) ResolveId(source string, importer string) (*ResolveIdResult, error) {
	return nil, nil
}
func (p *BasePlugin) Load(id string) (*LoadResult, error)                        { return nil, nil }
func (p *BasePlugin) Transform(code string, id string) (*TransformResult, error) { return nil, nil }
func (p *BasePlugin) ConfigureServer(server any) error                           { return nil }
func (p *BasePlugin) HandleHotUpdate(file string) ([]string, error)              { return nil, nil }

type Middleware func(http.Handler) http.Handler

type Container struct {
	plugins     []Plugin
	middlewares []Middleware
}

func NewContainer() *Container {
	return &Container{
		plugins:     []Plugin{},
		middlewares: []Middleware{},
	}
}

func (c *Container) Add(p Plugin) {
	c.plugins = append(c.plugins, p)
}

func (c *Container) AddMiddleware(m Middleware) {
	c.middlewares = append(c.middlewares, m)
}

func (c *Container) Plugins() []Plugin {
	return c.plugins
}

func (c *Container) Apply(handler http.Handler) http.Handler {
	for i := len(c.middlewares) - 1; i >= 0; i-- {
		handler = c.middlewares[i](handler)
	}
	return handler
}

func (c *Container) ResolveId(source string, importer string) (*ResolveIdResult, error) {
	for _, p := range c.plugins {
		result, err := p.ResolveId(source, importer)
		if err != nil {
			return nil, err
		}
		if result != nil {
			return result, nil
		}
	}
	return nil, nil
}

func (c *Container) Load(id string) (*LoadResult, error) {
	for _, p := range c.plugins {
		result, err := p.Load(id)
		if err != nil {
			return nil, err
		}
		if result != nil {
			return result, nil
		}
	}
	return nil, nil
}

func (c *Container) Transform(code string, id string) (*TransformResult, error) {
	result := code
	for _, p := range c.plugins {
		tr, err := p.Transform(result, id)
		if err != nil {
			return nil, err
		}
		if tr != nil {
			result = tr.Code
		}
	}
	return &TransformResult{Code: result}, nil
}

func (c *Container) HandleHotUpdate(file string) ([]string, error) {
	var files []string
	for _, p := range c.plugins {
		result, err := p.HandleHotUpdate(file)
		if err != nil {
			return nil, err
		}
		files = append(files, result...)
	}
	return files, nil
}
