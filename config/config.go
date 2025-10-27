package config

import (
	"os"

	"github.com/pelletier/go-toml/v2"
)

type ServerConfig struct {
	Port       int               `toml:"port"`
	Host       string            `toml:"host"`
	StrictPort bool              `toml:"strictPort"`
	Open       bool              `toml:"open"`
	Cors       bool              `toml:"cors"`
	Headers    map[string]string `toml:"headers"`
}

type HMRConfig struct {
	Enabled  bool   `toml:"enabled"`
	Protocol string `toml:"protocol"`
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Path     string `toml:"path"`
}

type BuildConfig struct {
	OutDir       string `toml:"outDir"`
	AssetsDir    string `toml:"assetsDir"`
	SourceMap    bool   `toml:"sourcemap"`
	MinifyHTML   bool   `toml:"minify"`
	CssCodeSplit bool   `toml:"cssCodeSplit"`
	Target       string `toml:"target"`
}

type Config struct {
	Root      string           `toml:"root"`
	Base      string           `toml:"base"`
	PublicDir string           `toml:"publicDir"`
	CacheDir  string           `toml:"cacheDir"`
	Server    ServerConfig     `toml:"server"`
	HMR       HMRConfig        `toml:"hmr"`
	Build     BuildConfig      `toml:"build"`
	Plugins   []map[string]any `toml:"plugins"`
	Define    map[string]any   `toml:"define"`
}

func DefaultConfig() *Config {
	return &Config{
		Root:      ".",
		Base:      "/",
		PublicDir: "public",
		CacheDir:  ".orbit",
		Server: ServerConfig{
			Port:       5173,
			Host:       "localhost",
			StrictPort: false,
			Open:       false,
			Cors:       true,
			Headers:    make(map[string]string),
		},
		HMR: HMRConfig{
			Enabled:  true,
			Protocol: "ws",
			Path:     "/__hmr",
		},
		Build: BuildConfig{
			OutDir:       "dist",
			AssetsDir:    "assets",
			SourceMap:    false,
			MinifyHTML:   true,
			CssCodeSplit: true,
			Target:       "es2015",
		},
		Plugins: []map[string]any{},
		Define:  make(map[string]any),
	}
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig(), nil
	}

	cfg := DefaultConfig()
	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) SaveConfig(path string) error {
	data, err := toml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
