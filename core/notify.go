package hfd

import (
	"errors"
	"os/exec"
)

// Notify sends a desktop notification.
//
// On Linux, uses notify-send (libnotify-bin). A later phase will switch
// to GNotification/D-Bus directly.
func Notify(title, body string) error {
	path, err := exec.LookPath("notify-send")
	if err != nil {
		return errors.New("hfd: Notify requires libnotify-bin (notify-send)")
	}
	if body == "" {
		return exec.Command(path, title).Run()
	}
	return exec.Command(path, "--app-name=HFD", title, body).Run()
}
