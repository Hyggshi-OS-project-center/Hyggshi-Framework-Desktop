//go:build !linux && !windows && !darwin

package hfd

import "errors"

const stubMsg = "hfd: this platform is not yet supported — see docs/PHASE5-BACKENDS.md"

type stubBackend struct{}

func newEngine(opts Options) backend                                           { return stubBackend{} }
func (stubBackend) run() error                                                 { return errors.New(stubMsg) }
func (stubBackend) emit(string, any) error                                     { return errors.New(stubMsg) }
func (stubBackend) setTitle(string) error                                      { return errors.New(stubMsg) }
func (stubBackend) closeWindow() error                                         { return errors.New(stubMsg) }
func (stubBackend) minimizeWindow() error                                      { return errors.New(stubMsg) }
func (stubBackend) maximizeWindow() error                                      { return errors.New(stubMsg) }
func (stubBackend) unmaximizeWindow() error                                    { return errors.New(stubMsg) }
func (stubBackend) toggleMaximize() (bool, error)                              { return false, errors.New(stubMsg) }
func (stubBackend) isMaximized() (bool, error)                                  { return false, errors.New(stubMsg) }
func (stubBackend) startDrag() error                                           { return errors.New(stubMsg) }
func (stubBackend) setClipboard(string) error                                  { return errors.New(stubMsg) }
func (stubBackend) getClipboard() (string, error)                              { return "", errors.New(stubMsg) }
func (stubBackend) openFileDialog(string, string, string) (string, bool, error) { return "", false, errors.New(stubMsg) }
func (stubBackend) openFolderDialog(string, string) (string, bool, error)         { return "", false, errors.New(stubMsg) }
func (stubBackend) saveFileDialog(string, string) (string, bool, error)        { return "", false, errors.New(stubMsg) }
func (stubBackend) showMessage(string, string, int) (bool, error)              { return false, errors.New(stubMsg) }
