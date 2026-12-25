package hfd

import (
	"errors"
	"os"
	"sync"
)

// ── Global state ─────────────────────────────────────────────────────────
// A desktop app is one-per-process; these globals are the canonical state.

var (
	curMu      sync.Mutex
	curBackend backend
)

// Run opens the window + webview, loads index.html, and blocks until the
// window is closed. May only be called once per process.
//
// If the environment variable HFD_CODEGEN=bindings is set, Run prints the
// type-safe binding schema to stdout and exits immediately (no window).
func Run(opts Options) error {
	// Codegen mode: the CLI runs `HFD_CODEGEN=bindings go run .` to collect
	// the schema JSON — exits before any GTK code runs.
	if os.Getenv("HFD_CODEGEN") == "bindings" {
		os.Stdout.Write(buildBindingsSchema())
		return nil
	}

	// Pick up the dev URL from the environment if not set explicitly.
	if dev := os.Getenv("HFD_DEV_URL"); dev != "" && opts.DevURL == "" {
		opts.DevURL = dev
	}

	opts.defaults()

	curMu.Lock()
	if curBackend != nil {
		curMu.Unlock()
		return errors.New("hfd: Run may only be called once per process")
	}
	b := newEngine(opts)
	curBackend = b
	curMu.Unlock()

	return b.run()
}

// Emit sends a Go → JS event. JS listens with hfd.on(name, callback).
// Safe to call from any goroutine; JSON marshaling happens on the caller.
func Emit(name string, payload any) error {
	curMu.Lock()
	b := curBackend
	curMu.Unlock()
	if b == nil {
		return errors.New("hfd: Emit before Run")
	}
	return b.emit(name, payload)
}

// getBackend returns the current backend or an error if Run hasn't been called.
func getBackend() (backend, error) {
	curMu.Lock()
	b := curBackend
	curMu.Unlock()
	if b == nil {
		return nil, errors.New("hfd: not running (call Run first)")
	}
	return b, nil
}
