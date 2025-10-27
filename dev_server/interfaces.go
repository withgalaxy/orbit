package dev_server

import (
	"net/http"
)

type PageCompiler interface {
	Compile(path string, params map[string]string) (string, error)
	GetDependencies(path string) ([]string, error)
}

type EndpointHandler interface {
	Handle(path string, w http.ResponseWriter, r *http.Request, params map[string]string) error
}

type MiddlewareContext interface {
	GetRequest() *http.Request
	GetResponseWriter() http.ResponseWriter
	Set(key string, value interface{})
	Get(key string) interface{}
}

type MiddlewareFunc func(MiddlewareContext) error

type ChangeDetector interface {
	DetectChange(filePath string) (ChangeInfo, error)
	Clear()
}

type ChangeInfo struct {
	Changed         bool
	ChangeType      string
	AffectedFiles   []string
	NeedsFullReload bool
}

type Config struct {
	RootDir   string
	PagesDir  string
	PublicDir string
	Port      int
	Verbose   bool
}
