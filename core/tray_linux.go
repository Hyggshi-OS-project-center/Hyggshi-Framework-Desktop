//go:build linux && hfd_tray

package hfd

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
)

// Tray backend for Linux: StatusNotifierItem (SNI) + DBusMenu over D-Bus.
// Enabled with `-tags hfd_tray`; without the tag the core keeps 0 external deps.

var (
	trayOnce sync.Once
	trayErr  error
	traySvc  *trayService
)

func (e *engine) setTray(opts TrayOptions) error {
	trayOnce.Do(func() {
		traySvc, trayErr = startTray(opts)
	})
	if trayErr != nil {
		return trayErr
	}
	traySvc.replaceItems(opts.Items)
	return nil
}

func (e *engine) trayAction(action string) {
	_ = e.emit("tray", map[string]any{"action": action})
}

// ── StatusNotifierItem ───────────────────────────────────────────────────

type sniTooltip struct {
	IconName string
	Pixmap   []sniIcon
	Title    string
	Body     string
}

type sniIcon struct {
	W, H int32
	Data []byte
}

type trayService struct {
	mu    sync.Mutex
	conn  *dbus.Conn
	bus   string
	items []TrayItem
	byID  map[int32]string
	title string
	icon  string
	theme string
	rev   uint32
}

func startTray(opts TrayOptions) (*trayService, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, fmt.Errorf("hfd: tray needs a DBus session: %w", err)
	}
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	bus := fmt.Sprintf("org.hfd.tray.p%d.h%x", os.Getpid(), buf)
	if _, err := conn.RequestName(bus, dbus.NameFlagDoNotQueue); err != nil {
		return nil, fmt.Errorf("hfd: request tray bus name: %w", err)
	}

	svc := &trayService{
		conn:  conn,
		bus:   bus,
		title: "HFD",
		icon:  "applications-system",
		byID:  map[int32]string{},
	}
	svc.mu.Lock()
	svc.setStaticLocked(opts)
	svc.mu.Unlock()

	svcPath := dbus.ObjectPath("/StatusNotifierItem")
	menuPath := dbus.ObjectPath("/org/hfd/tray/menu")
	if err := conn.Export(svc, svcPath, "org.kde.StatusNotifierItem"); err != nil {
		return nil, fmt.Errorf("hfd: export SNI: %w", err)
	}
	if err := conn.Export(svc, svcPath, "org.freedesktop.DBus.Properties"); err != nil {
		return nil, fmt.Errorf("hfd: export SNI properties: %w", err)
	}
	if err := conn.Export(svc, menuPath, "com.canonical.dbusmenu"); err != nil {
		return nil, fmt.Errorf("hfd: export dbusmenu: %w", err)
	}
	if err := conn.Export(svc, menuPath, "org.freedesktop.DBus.Properties"); err != nil {
		return nil, fmt.Errorf("hfd: export menu properties: %w", err)
	}

	svc.mu.Lock()
	svc.buildMenuLocked(opts.Items)
	svc.mu.Unlock()

	// Register with the watcher.
	watcher := conn.Object("org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher")
	call := watcher.Call("org.kde.StatusNotifierWatcher.RegisterStatusNotifierItem", 0, bus)
	if call.Err != nil {
		return nil, fmt.Errorf("hfd: register SNI with watcher: %w", call.Err)
	}

	return svc, nil
}

func (s *trayService) setStaticLocked(opts TrayOptions) {
	if opts.Tooltip != "" {
		s.title = opts.Tooltip
	}
	icon := opts.IconPath
	if icon == "" {
		icon = "applications-system"
	}
	if strings.ContainsAny(icon, "/.") {
		abs, err := filepath.Abs(icon)
		if err == nil {
			icon = abs
		}
		s.theme = filepath.Dir(icon)
		s.icon = strings.TrimSuffix(filepath.Base(icon), filepath.Ext(icon))
	} else {
		s.icon = icon
		s.theme = ""
	}
}

func (s *trayService) buildMenuLocked(items []TrayItem) {
	s.items = items
	s.byID = map[int32]string{}
	for i, it := range items {
		s.byID[int32(i+1)] = it.Action
	}
	s.rev++
}

func (s *trayService) replaceItems(items []TrayItem) {
	s.mu.Lock()
	s.buildMenuLocked(items)
	s.mu.Unlock()
	_ = s.conn.Emit("/org/hfd/tray/menu", "com.canonical.dbusmenu.LayoutUpdated", s.rev, int32(0))
}

// ── D-Bus interface: org.kde.StatusNotifierItem ──────────────────────────

func (s *trayService) Activate(x, y int32) *dbus.Error {
	if gtkEngine != nil {
		gtkEngine.trayAction("__activate")
	}
	return nil
}

func (s *trayService) SecondaryActivate(x, y int32) *dbus.Error { return nil }
func (s *trayService) Scroll(delta int32, orientation string) *dbus.Error { return nil }
func (s *trayService) ContextMenu(x, y int32) *dbus.Error { return nil }

// ── D-Bus interface: org.freedesktop.DBus.Properties ─────────────────────

func (s *trayService) Get(iface, prop string) (dbus.Variant, *dbus.Error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch iface {
	case "org.kde.StatusNotifierItem":
		return s.sniProp(prop)
	case "com.canonical.dbusmenu":
		return s.menuProp(prop)
	}
	return dbus.Variant{}, nil
}

func (s *trayService) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch iface {
	case "org.kde.StatusNotifierItem":
		return s.sniAll(), nil
	case "com.canonical.dbusmenu":
		return map[string]dbus.Variant{
			"Version":    dbus.MakeVariant(uint32(3)),
			"TextDirection": dbus.MakeVariant("ltr"),
			"Status":     dbus.MakeVariant("normal"),
		}, nil
	}
	return nil, nil
}

func (s *trayService) Set(iface, prop string, val dbus.Variant) *dbus.Error { return nil }

func (s *trayService) sniProp(prop string) (dbus.Variant, *dbus.Error) {
	all := s.sniAll()
	if v, ok := all[prop]; ok {
		return v, nil
	}
	return dbus.Variant{}, nil
}

func (s *trayService) sniAll() map[string]dbus.Variant {
	tooltip := sniTooltip{
		IconName: s.icon,
		Pixmap:   []sniIcon{},
		Title:    s.title,
		Body:     "",
	}
	m := map[string]dbus.Variant{
		"Category":           dbus.MakeVariant("ApplicationStatus"),
		"Id":                 dbus.MakeVariant("hfd-tray"),
		"Title":              dbus.MakeVariant(s.title),
		"Status":             dbus.MakeVariant("Active"),
		"IconName":           dbus.MakeVariant(s.icon),
		"IconPixmap":         dbus.MakeVariant([]sniIcon{}),
		"OverlayIconName":    dbus.MakeVariant(""),
		"OverlayIconPixmap":  dbus.MakeVariant([]sniIcon{}),
		"AttentionIconName":  dbus.MakeVariant(""),
		"AttentionIconPixmap": dbus.MakeVariant([]sniIcon{}),
		"AttentionMovieName": dbus.MakeVariant(""),
		"ToolTip":            dbus.MakeVariant(tooltip),
		"ItemIsMenu":         dbus.MakeVariant(false),
		"Menu":               dbus.MakeVariant(dbus.ObjectPath("/org/hfd/tray/menu")),
	}
	if s.theme != "" {
		m["IconThemePath"] = dbus.MakeVariant(s.theme)
	}
	return m
}

// ── D-Bus interface: com.canonical.dbusmenu ──────────────────────────────

type menuVariant = dbus.Variant

func (s *trayService) menuProp(prop string) (dbus.Variant, *dbus.Error) {
	switch prop {
	case "Version":
		return dbus.MakeVariant(uint32(3)), nil
	case "TextDirection":
		return dbus.MakeVariant("ltr"), nil
	case "Status":
		return dbus.MakeVariant("normal"), nil
	}
	return dbus.Variant{}, nil
}

// GetLayout — the host calls this to build the context menu.
//
//	Signature: (i, i, as) → (u, (ia{sv}av))
func (s *trayService) GetLayout(parentId int32, depth int32, properties []string) (uint32, menuNode, *dbus.Error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	children := make([]dbus.Variant, 0, len(s.items))
	for i, it := range s.items {
		id := int32(i + 1)
		props := map[string]dbus.Variant{
			"label": dbus.MakeVariant(it.Label),
		}
		child := menuNode{
			ID:         id,
			Properties: props,
			Children:   []dbus.Variant{},
		}
		children = append(children, dbus.MakeVariant(child))
	}

	root := menuNode{
		ID:         0,
		Properties: map[string]dbus.Variant{"children-display": dbus.MakeVariant("submenu")},
		Children:   children,
	}

	return s.rev, root, nil
}

type menuNode struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}

// GetGroupProperties — returns properties for a set of item IDs.
func (s *trayService) GetGroupProperties(ids []int32, names []string) ([]struct {
	V0 int32
	V1 map[string]dbus.Variant
}, *dbus.Error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]struct {
		V0 int32
		V1 map[string]dbus.Variant
	}, 0, len(ids))
	for _, id := range ids {
		idx := int(id) - 1
		if idx < 0 || idx >= len(s.items) {
			continue
		}
		out = append(out, struct {
			V0 int32
			V1 map[string]dbus.Variant
		}{id, map[string]dbus.Variant{"label": dbus.MakeVariant(s.items[idx].Label)}})
	}
	return out, nil
}

// Event — the host fires this when the user clicks a menu item.
func (s *trayService) Event(id int32, eventId string, data dbus.Variant, timestamp uint32) *dbus.Error {
	if eventId != "clicked" {
		return nil
	}
	s.mu.Lock()
	action, ok := s.byID[id]
	s.mu.Unlock()
	if ok && gtkEngine != nil {
		gtkEngine.trayAction(action)
	}
	return nil
}

func (s *trayService) AboutToShow(id int32) (bool, *dbus.Error)   { return false, nil }
func (s *trayService) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return nil, nil, nil
}
func (s *trayService) EventGroup(events []struct {
	V0 int32
	V1 string
	V2 dbus.Variant
	V3 uint32
}) ([]int32, *dbus.Error) {
	for _, ev := range events {
		_ = s.Event(ev.V0, ev.V1, ev.V2, ev.V3)
	}
	return nil, nil
}
