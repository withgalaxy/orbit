package wasm

import (
	"fmt"
)

func GenerateLoader(wasmPath, moduleID string) string {
	return fmt.Sprintf(`
(function() {
	const wasmPath = "%s";
	const moduleId = "%s";
	
	window.__orbitWasmModules = window.__orbitWasmModules || {};
	
	window.loadWasmModule = async function(modId, path) {
		try {
			const go = new Go();
			const result = await WebAssembly.instantiateStreaming(
				fetch(path),
				go.importObject
			);
			
			window.__orbitWasmModules[modId] = {
				instance: result.instance,
				go: go
			};
			
			go.run(result.instance);
			console.log('[WASM] Module loaded:', modId);
		} catch (err) {
			console.error('[WASM] Failed to load module:', err);
			throw err;
		}
	};
	
	loadWasmModule(moduleId, wasmPath);
})();
`, wasmPath, moduleID)
}
