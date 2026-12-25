// Package hfd — Go runtime of Hyggshi Framework Desktop.
//
// Architecture:
//   - Go:              runtime + native API (this package).
//   - TypeScript:      CLI/devtools (hfd-cli).
//   - React/Vue:       optional frontends.
//   - GTK + WebKitGTK: window + webview on Linux.
//   - IPC:             postMessage (JS→Go) + evaluate_javascript (Go→JS).
package hfd

import "io/fs"

// Options configures the HFD application.
type Options struct {
	// ── Window ────────────────────────────────────────────────────────

	// Title is the window title. Default: "HFD App".
	Title string

	// Width and Height set the initial window size. Default: 1024×768.
	Width  int
	Height int

	// Frameless removes the native window decorations (title bar and borders),
	// allowing the web frontend to render a custom title bar. Default: false.
	Frameless bool

	// ── Assets ────────────────────────────────────────────────────────

	// Assets holds the frontend build output (the root must contain index.html).
	// Use fs.Sub(embedFS, "frontend/dist") if the embed has a prefix.
	// Nil → serves only the runtime JS + a default index page.
	Assets fs.FS

	// Debug enables the WebKit Inspector (right-click → Inspect Element)
	// and pipes console.log/error to stdout/stderr.
	Debug bool

	// DevURL loads a dev server instead of the embedded assets.
	// Example: "http://localhost:5173" (vite dev server).
	// The CLI may also set it via the HFD_DEV_URL environment variable.
	DevURL string

	// ── Menu ──────────────────────────────────────────────────────────

	// MenuLabel is the label of the top-level menu. Default: "Menu".
	MenuLabel string

	// Menu defines the items in the menu bar. When an item is selected,
	// JS receives the "menu" event with payload {action: <Action>}.
	Menu []MenuItem

	// ── Security ──────────────────────────────────────────────────────

	// AllowOrigins restricts which page origins may call IPC via window.hfd.
	// Glob patterns: "hfd://app/*", "http://localhost:5173/*".
	//
	//   nil (unset)     → default [hfd://app/*] (+ devURL/* if DevURL is set).
	//   empty slice []  → block ALL origins.
	AllowOrigins []string

	// CSP is the Content-Security-Policy injected as a <meta> tag at
	// DOCUMENT_START (before any page script runs).
	// Example: "default-src hfd://app/; script-src hfd://app/ 'unsafe-inline'".
	// Empty → no CSP is set.
	CSP string
}

// defaults fills in zero-value fields with sensible defaults.
func (o *Options) defaults() {
	if o.Title == "" {
		o.Title = "HFD App"
	}
	if o.Width <= 0 {
		o.Width = 1024
	}
	if o.Height <= 0 {
		o.Height = 768
	}
}
