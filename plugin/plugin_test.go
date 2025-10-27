package plugin

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testPlugin struct {
	BasePlugin
	name string
}

func (p *testPlugin) Name() string {
	return p.name
}

func (p *testPlugin) Transform(code string, id string) (*TransformResult, error) {
	return &TransformResult{Code: code + "// transformed"}, nil
}

func TestNewContainer(t *testing.T) {
	c := NewContainer()
	if c == nil {
		t.Fatal("expected container")
	}
	if len(c.Plugins()) != 0 {
		t.Error("expected empty plugins")
	}
}

func TestContainer_Add(t *testing.T) {
	c := NewContainer()
	p := &testPlugin{name: "test"}

	c.Add(p)

	if len(c.Plugins()) != 1 {
		t.Errorf("expected 1 plugin, got %d", len(c.Plugins()))
	}
	if c.Plugins()[0].Name() != "test" {
		t.Error("plugin not added correctly")
	}
}

func TestContainer_Transform(t *testing.T) {
	c := NewContainer()
	c.Add(&testPlugin{name: "p1"})
	c.Add(&testPlugin{name: "p2"})

	result, err := c.Transform("code", "file.js")
	if err != nil {
		t.Fatal(err)
	}

	expected := "code// transformed// transformed"
	if result.Code != expected {
		t.Errorf("expected %q, got %q", expected, result.Code)
	}
}

func TestContainer_ResolveId(t *testing.T) {
	c := NewContainer()
	p := &testPlugin{name: "test"}
	c.Add(p)

	result, err := c.ResolveId("module", "importer")
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Error("expected nil result from base plugin")
	}
}

func TestContainer_Load(t *testing.T) {
	c := NewContainer()
	p := &testPlugin{name: "test"}
	c.Add(p)

	result, err := c.Load("file.js")
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Error("expected nil result from base plugin")
	}
}

func TestContainer_HandleHotUpdate(t *testing.T) {
	c := NewContainer()
	p := &testPlugin{name: "test"}
	c.Add(p)

	files, err := c.HandleHotUpdate("file.js")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Error("expected empty files")
	}
}

func TestContainer_Middleware(t *testing.T) {
	c := NewContainer()

	called := false
	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			next.ServeHTTP(w, r)
		})
	}

	c.AddMiddleware(mw)

	handler := c.Apply(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !called {
		t.Error("middleware not called")
	}
}

func TestContainer_MultipleMiddleware(t *testing.T) {
	c := NewContainer()

	var order []int

	mw1 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			order = append(order, 1)
			next.ServeHTTP(w, r)
		})
	}

	mw2 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			order = append(order, 2)
			next.ServeHTTP(w, r)
		})
	}

	c.AddMiddleware(mw1)
	c.AddMiddleware(mw2)

	handler := c.Apply(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if len(order) != 2 || order[0] != 1 || order[1] != 2 {
		t.Errorf("expected [1 2], got %v", order)
	}
}

type errorPlugin struct {
	BasePlugin
}

func (p *errorPlugin) Name() string { return "error" }

func (p *errorPlugin) Transform(code string, id string) (*TransformResult, error) {
	return nil, errors.New("transform error")
}

func TestContainer_TransformError(t *testing.T) {
	c := NewContainer()
	c.Add(&errorPlugin{})

	_, err := c.Transform("code", "file.js")
	if err == nil {
		t.Error("expected error")
	}
}
