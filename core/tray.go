package hfd

import "errors"

// TrayItem is one item in the system tray context menu.
// When the user clicks the item, the app receives the "tray" event
// with payload {"action": Action}.
type TrayItem struct {
	Label  string
	Action string
}

// TrayOptions describes the system tray icon, tooltip, and menu.
//
// IconPath: an image path OR an icon name in the system theme.
//   - empty string            → default icon "applications-system"
//   - "system-search"         → used as the theme IconName (no '/', no ext)
//   - "/path/to/icon.png"     → directory is added to IconThemePath,
//     file name (without ext) as IconName
type TrayOptions struct {
	IconPath string
	Tooltip  string
	Items    []TrayItem
}

// SetTray registers the system tray icon (StatusNotifierItem on Linux).
//
// Linux: must be built with `-tags hfd_tray` (enables the godbus dependency).
// Left-click on the icon → "tray" event {action:"__activate"};
// click on a menu item → "tray" event {action:<Action>}.
func SetTray(opts TrayOptions) error {
	b, err := getBackend()
	if err != nil {
		return err
	}
	tb, ok := b.(trayBackend)
	if !ok {
		return errors.New("hfd: SetTray not supported on this backend (linux: build with -tags hfd_tray)")
	}
	return tb.setTray(opts)
}
