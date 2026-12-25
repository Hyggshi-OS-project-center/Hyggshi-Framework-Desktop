package hfd

// SetClipboard writes text to the system clipboard.
func SetClipboard(text string) error {
	b, err := getBackend()
	if err != nil {
		return err
	}
	return b.setClipboard(text)
}

// GetClipboard reads text from the system clipboard (empty string if no text).
func GetClipboard() (string, error) {
	b, err := getBackend()
	if err != nil {
		return "", err
	}
	return b.getClipboard()
}
