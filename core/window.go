package hfd

// SetTitle changes the window title at runtime.
func SetTitle(title string) error {
	b, err := getBackend()
	if err != nil {
		return err
	}
	return b.setTitle(title)
}

// CloseWindow closes the window (ends the main loop → Run returns).
func CloseWindow() error {
	b, err := getBackend()
	if err != nil {
		return err
	}
	return b.closeWindow()
}

// MinimizeWindow minimizes (iconifies) the application window.
func MinimizeWindow() error {
	b, err := getBackend()
	if err != nil {
		return err
	}
	return b.minimizeWindow()
}

// MaximizeWindow maximizes the application window.
func MaximizeWindow() error {
	b, err := getBackend()
	if err != nil {
		return err
	}
	return b.maximizeWindow()
}

// UnmaximizeWindow restores the application window from maximized state.
func UnmaximizeWindow() error {
	b, err := getBackend()
	if err != nil {
		return err
	}
	return b.unmaximizeWindow()
}

// ToggleMaximize toggles between maximized and restored states.
// Returns the new maximized state (true if now maximized).
func ToggleMaximize() (bool, error) {
	b, err := getBackend()
	if err != nil {
		return false, err
	}
	return b.toggleMaximize()
}

// IsMaximized checks if the window is currently maximized.
func IsMaximized() (bool, error) {
	b, err := getBackend()
	if err != nil {
		return false, err
	}
	return b.isMaximized()
}

// StartDrag initiates interactive window movement dragging (move-drag).
// Call this during a mouse-down event on a custom title bar / draggable area.
func StartDrag() error {
	b, err := getBackend()
	if err != nil {
		return err
	}
	return b.startDrag()
}
