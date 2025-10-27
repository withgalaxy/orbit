package wasm

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Compiler struct {
	TempDir   string
	CacheDir  string
	UseTinyGo bool
}

type CompiledModule struct {
	WasmPath string
	Hash     string
}

type CompileOptions struct {
	UseTinyGo     bool
	ModuleName    string
	ModuleVersion string
	ModulePath    string
}

func NewCompiler(tempDir, cacheDir string) *Compiler {
	return &Compiler{
		TempDir:  tempDir,
		CacheDir: cacheDir,
	}
}

func (c *Compiler) Compile(code, id string, opts *CompileOptions) (*CompiledModule, error) {
	if opts == nil {
		opts = &CompileOptions{}
	}

	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(code)))[:8]

	cachedWasm := filepath.Join(c.CacheDir, fmt.Sprintf("script-%s.wasm", hash))
	if _, err := os.Stat(cachedWasm); err == nil {
		return &CompiledModule{
			WasmPath: cachedWasm,
			Hash:     hash,
		}, nil
	}

	buildDir := filepath.Join(c.TempDir, hash)
	if err := os.MkdirAll(buildDir, 0755); err != nil {
		return nil, fmt.Errorf("create build dir: %w", err)
	}
	defer os.RemoveAll(buildDir)

	mainGo := filepath.Join(buildDir, "main.go")
	if err := os.WriteFile(mainGo, []byte(code), 0644); err != nil {
		return nil, fmt.Errorf("write main.go: %w", err)
	}

	goMod := filepath.Join(buildDir, "go.mod")
	moduleContent := fmt.Sprintf("module wasmscript\n\ngo 1.21\n")
	if opts.ModuleName != "" && opts.ModulePath != "" {
		moduleContent += fmt.Sprintf("\nrequire %s %s\n", opts.ModuleName, opts.ModuleVersion)
		moduleContent += fmt.Sprintf("\nreplace %s => %s\n", opts.ModuleName, opts.ModulePath)
	}
	if err := os.WriteFile(goMod, []byte(moduleContent), 0644); err != nil {
		return nil, fmt.Errorf("write go.mod: %w", err)
	}

	tidyCmd := exec.Command("go", "mod", "tidy")
	tidyCmd.Dir = buildDir
	if output, err := tidyCmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go mod tidy failed: %s\n%s", err, output)
	}

	outWasm := filepath.Join(buildDir, "script.wasm")
	absOutWasm, err := filepath.Abs(outWasm)
	if err != nil {
		absOutWasm = outWasm
	}

	var cmd *exec.Cmd
	useTinyGo := opts.UseTinyGo || c.UseTinyGo
	if useTinyGo && isTinyGoAvailable() {
		cmd = exec.Command("tinygo", "build", "-o", absOutWasm, "-target", "wasm", ".")
		cmd.Dir = buildDir
	} else {
		cmd = exec.Command("go", "build", "-o", absOutWasm, ".")
		cmd.Dir = buildDir
		cmd.Env = append(os.Environ(),
			"GOOS=js",
			"GOARCH=wasm",
		)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("compile failed: %s\n%s", err, output)
	}

	if _, err := os.Stat(outWasm); os.IsNotExist(err) {
		return nil, fmt.Errorf("wasm file not generated at %s", outWasm)
	}

	if err := os.MkdirAll(c.CacheDir, 0755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}

	finalWasm := filepath.Join(c.CacheDir, fmt.Sprintf("script-%s.wasm", hash))
	data, err := os.ReadFile(outWasm)
	if err != nil {
		return nil, fmt.Errorf("read wasm: %w", err)
	}
	if err := os.WriteFile(finalWasm, data, 0644); err != nil {
		return nil, fmt.Errorf("write cached wasm: %w", err)
	}

	return &CompiledModule{
		WasmPath: finalWasm,
		Hash:     hash,
	}, nil
}

func isTinyGoAvailable() bool {
	_, err := exec.LookPath("tinygo")
	return err == nil
}
