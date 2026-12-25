package hfd

import "testing"

func TestWebkitPatternDropsOnlyThePort(t *testing.T) {
	for in, want := range map[string]string{
		"hfd://app/*":                  "hfd://app/*",
		"http://localhost:5173/*":      "http://localhost/*",
		"http://127.0.0.1:*/*":         "http://127.0.0.1/*",
		"http://[::1]:5173/*":          "http://[::1]/*",
		"https://example.com/a:b/*":    "https://example.com/a:b/*",
		"https://*.example.com:8443/*": "https://*.example.com/*",
	} {
		if got := webkitPattern(in); got != want {
			t.Errorf("webkitPattern(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDefaultOrigins(t *testing.T) {
	res := compileOrigins(bridgeOrigins(Options{DevURL: "http://localhost:5173/index.html"}))
	for uri, want := range map[string]bool{
		"hfd://app/index.html":           true,
		"http://localhost:5173/":         true,
		"http://localhost:5174/":         false,
		"http://localhost:5173.evil.io/": false,
		"https://example.com/":           false,
	} {
		if got := matchesAny(res, uri); got != want {
			t.Errorf("bridge allowed(%q) = %v, want %v", uri, got, want)
		}
	}
}

func TestNavigationKeepsAppPagesWhenBridgeDisabled(t *testing.T) {
	opts := Options{AllowOrigins: []string{}, AllowNavigation: []string{"https://login.example.com/*"}}
	nav := compileOrigins(navigationOrigins(opts))
	if !matchesAny(nav, "hfd://app/index.html") || !matchesAny(nav, "https://login.example.com/a") {
		t.Error("expected app and AllowNavigation pages to be navigable")
	}
	if matchesAny(nav, "https://example.com/") || matchesAny(compileOrigins(bridgeOrigins(opts)), "hfd://app/x") {
		t.Error("expected other pages blocked and the bridge disabled")
	}
}
