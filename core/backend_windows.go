//go:build windows

package hfd

// backend_windows.go — WebView2 scaffold for Phase 6.
// Cross-compiles (GOOS=windows go build ✓) but returns an error at runtime.

import "errors"

const windowsMsg = "hfd: Windows backend (WebView2) is not yet implemented — see docs/PHASE5-BACKENDS.md"

type windowsBackend struct{}

func newEngine(opts Options) backend                                                  { return windowsBackend{} }
func (windowsBackend) run() error                                                     { return errors.New(windowsMsg) }
func (windowsBackend) emit(string, any) error                                         { return errors.New(windowsMsg) }
func (windowsBackend) setTitle(string) error                                          { return errors.New(windowsMsg) }
func (windowsBackend) closeWindow() error                                             { return errors.New(windowsMsg) }
func (windowsBackend) minimizeWindow() error                                          { return errors.New(windowsMsg) }
func (windowsBackend) maximizeWindow() error                                          { return errors.New(windowsMsg) }
func (windowsBackend) unmaximizeWindow() error                                        { return errors.New(windowsMsg) }
func (windowsBackend) toggleMaximize() (bool, error)                                  { return false, errors.New(windowsMsg) }
func (windowsBackend) isMaximized() (bool, error)                                      { return false, errors.New(windowsMsg) }
func (windowsBackend) startDrag() error                                               { return errors.New(windowsMsg) }
func (windowsBackend) setClipboard(string) error                                      { return errors.New(windowsMsg) }
func (windowsBackend) getClipboard() (string, error)                                  { return "", errors.New(windowsMsg) }
func (windowsBackend) openFileDialog(string, string, string) (string, bool, error)    { return "", false, errors.New(windowsMsg) }
func (windowsBackend) openFolderDialog(string, string) (string, bool, error)            { return "", false, errors.New(windowsMsg) }
func (windowsBackend) saveFileDialog(string, string) (string, bool, error)            { return "", false, errors.New(windowsMsg) }
func (windowsBackend) showMessage(string, string, int) (bool, error)                  { return false, errors.New(windowsMsg) }
