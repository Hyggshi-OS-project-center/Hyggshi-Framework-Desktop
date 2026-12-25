package hfd

// backend is the platform-specific rendering + native API engine.
//
// Implementations:
//   - backend_linux.go:   GTK3 + WebKitGTK 4.1
//   - backend_darwin.go:  WKWebView (scaffold)
//   - backend_windows.go: WebView2 (scaffold)
//   - backend_stub.go:    unsupported platforms
//
// All methods are safe for concurrent use unless stated otherwise.
type backend interface {
	// run opens the window, starts the main loop, and blocks until the
	// window is closed. Must be called from the main OS thread on platforms
	// that require it (GTK, Cocoa).
	run() error

	// emit sends a Go → JS event. Safe from any goroutine.
	emit(name string, payload any) error

	// ── Window ────────────────────────────────────────────────────────

	setTitle(title string) error
	closeWindow() error
	minimizeWindow() error
	maximizeWindow() error
	unmaximizeWindow() error
	toggleMaximize() (bool, error)
	isMaximized() (bool, error)
	startDrag() error

	// ── Clipboard ─────────────────────────────────────────────────────

	setClipboard(text string) error
	getClipboard() (string, error)

	// ── Dialogs ───────────────────────────────────────────────────────

	openFileDialog(title, serializedFilters, startDir string) (string, bool, error)
	openFolderDialog(title, startDir string) (string, bool, error)
	saveFileDialog(title, suggestedName string) (string, bool, error)
	showMessage(title, message string, level int) (bool, error)
}

// trayBackend is an optional extension — backends that support system tray
// implement this interface.
type trayBackend interface {
	setTray(opts TrayOptions) error
}
