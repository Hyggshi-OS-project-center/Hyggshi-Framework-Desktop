//go:build darwin

package hfd

// backend_darwin.go — WKWebView scaffold for Phase 6.
// Cross-compiles (GOOS=darwin go build ✓) but returns an error at runtime.

import "errors"

const darwinMsg = "hfd: macOS backend (WKWebView) is not yet implemented — see docs/PHASE5-BACKENDS.md"

type darwinBackend struct{}

func newEngine(opts Options) backend                                                 { return darwinBackend{} }
func (darwinBackend) run() error                                                     { return errors.New(darwinMsg) }
func (darwinBackend) emit(string, any) error                                         { return errors.New(darwinMsg) }
func (darwinBackend) setTitle(string) error                                          { return errors.New(darwinMsg) }
func (darwinBackend) closeWindow() error                                             { return errors.New(darwinMsg) }
func (darwinBackend) minimizeWindow() error                                          { return errors.New(darwinMsg) }
func (darwinBackend) maximizeWindow() error                                          { return errors.New(darwinMsg) }
func (darwinBackend) unmaximizeWindow() error                                        { return errors.New(darwinMsg) }
func (darwinBackend) toggleMaximize() (bool, error)                                  { return false, errors.New(darwinMsg) }
func (darwinBackend) isMaximized() (bool, error)                                      { return false, errors.New(darwinMsg) }
func (darwinBackend) startDrag() error                                               { return errors.New(darwinMsg) }
func (darwinBackend) setClipboard(string) error                                      { return errors.New(darwinMsg) }
func (darwinBackend) getClipboard() (string, error)                                  { return "", errors.New(darwinMsg) }
func (darwinBackend) openFileDialog(string, string, string) (string, bool, error)    { return "", false, errors.New(darwinMsg) }
func (darwinBackend) openFolderDialog(string, string) (string, bool, error)            { return "", false, errors.New(darwinMsg) }
func (darwinBackend) saveFileDialog(string, string) (string, bool, error)            { return "", false, errors.New(darwinMsg) }
func (darwinBackend) showMessage(string, string, int) (bool, error)                  { return false, errors.New(darwinMsg) }
