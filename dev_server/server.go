package dev_server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/withgalaxy/orbit/config"
	"github.com/withgalaxy/orbit/hmr"
	"github.com/withgalaxy/orbit/plugin"
)

type Server struct {
	Config  *config.Config
	Plugins *plugin.Container
	HMR     *hmr.Server
	Watcher *fsnotify.Watcher
	mux     *http.ServeMux
	server  *http.Server
	ctx     context.Context
	cancel  context.CancelFunc
}

func New(cfg *config.Config) (*Server, error) {
	if cfg == nil {
		cfg = config.DefaultConfig()
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create watcher: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	s := &Server{
		Config:  cfg,
		Plugins: plugin.NewContainer(),
		HMR:     hmr.NewServer(),
		Watcher: watcher,
		mux:     http.NewServeMux(),
		ctx:     ctx,
		cancel:  cancel,
	}

	s.setupRoutes()
	return s, nil
}

func (s *Server) serveHMRClient(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript")
	w.Write([]byte(`// HMR Client
(function() {
  const socket = new WebSocket('ws://' + location.host + '/__hmr');
  socket.addEventListener('message', (event) => {
    const data = JSON.parse(event.data);
    if (data.type === 'reload') {
      location.reload();
    }
  });
})();`))
}

func (s *Server) setupRoutes() {
	hmrPath := s.Config.HMR.Path
	if hmrPath == "" {
		hmrPath = "/__hmr"
	}

	s.mux.HandleFunc(hmrPath, s.HMR.HandleWebSocket)
	s.mux.HandleFunc("/__hmr/client.js", s.serveHMRClient)
	s.mux.HandleFunc("/", s.handleRequest)
}

func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	handler := s.Plugins.Apply(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.HasPrefix(r.URL.Path, "/"+s.Config.Base) {
			s.serveStatic(w, r)
			return
		}

		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("404 - Not Found"))
	}))

	handler.ServeHTTP(w, r)
}

func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request) {
	// Try .galaxy first for built assets (wasm_exec.js, _assets, etc)
	galaxyPath := filepath.Join(".galaxy", "server", r.URL.Path)
	if info, err := os.Stat(galaxyPath); err == nil && !info.IsDir() {
		http.ServeFile(w, r, galaxyPath)
		return
	}

	// Fall back to public directory
	publicDir := s.Config.PublicDir
	if publicDir == "" {
		publicDir = "public"
	}

	path := filepath.Join(publicDir, r.URL.Path)

	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	http.ServeFile(w, r, path)
}

func (s *Server) Start() error {
	if s.Config.HMR.Enabled {
		s.HMR.Start()
		go s.watchFiles()
	}

	for _, p := range s.Plugins.Plugins() {
		if err := p.ConfigureServer(s); err != nil {
			return fmt.Errorf("configure plugin %s: %w", p.Name(), err)
		}
	}

	addr := fmt.Sprintf("%s:%d", s.Config.Server.Host, s.Config.Server.Port)
	s.server = &http.Server{
		Addr:    addr,
		Handler: s.mux,
	}

	log.Printf("🚀 Dev server running at http://%s\n", addr)

	return s.server.ListenAndServe()
}

func (s *Server) watchFiles() {
	root := s.Config.Root
	if root == "" {
		root = "."
	}

	if err := s.Watcher.Add(root); err != nil {
		log.Printf("watch error: %v", err)
		return
	}

	debounce := time.NewTimer(100 * time.Millisecond)
	debounce.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case event, ok := <-s.Watcher.Events:
			if !ok {
				return
			}

			if event.Op&fsnotify.Write == fsnotify.Write {
				debounce.Reset(100 * time.Millisecond)
			}
		case <-debounce.C:
			s.HMR.BroadcastReload()
		case err, ok := <-s.Watcher.Errors:
			if !ok {
				return
			}
			log.Printf("watch error: %v", err)
		}
	}
}

func (s *Server) Close() error {
	s.cancel()
	if s.Watcher != nil {
		s.Watcher.Close()
	}
	if s.server != nil {
		return s.server.Shutdown(context.Background())
	}
	return nil
}

func (s *Server) Use(p plugin.Plugin) {
	s.Plugins.Add(p)
	if err := p.ConfigResolved(s.Config); err != nil {
		log.Printf("plugin %s config error: %v", p.Name(), err)
	}
}
