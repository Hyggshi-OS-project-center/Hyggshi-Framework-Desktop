//go:build linux

package hfd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

func TestCSPIsEnforced(t *testing.T)            { expectScenario(t, "sec-csp") }
func TestPageCannotReadToken(t *testing.T)      { expectScenario(t, "sec-token") }
func TestBridgeOnDevURLWithPort(t *testing.T)   { expectScenario(t, "sec-devurl") }
func TestBridgeRespectsPort(t *testing.T)       { expectScenario(t, "sec-otherport") }
func TestForeignNavigationBlocked(t *testing.T) { expectScenario(t, "sec-navblocked") }
func TestAllowNavigation(t *testing.T)          { expectScenario(t, "sec-navallowed") }

func runSecurityScenario(kind string) int {
	passed := false
	pass := func() { passed = true; _ = CloseWindow() }
	Bind("done", func(string) (any, error) { pass(); return nil, nil })
	Bind("fail", func(a string) (any, error) {
		fmt.Println("JS failure:", a)
		_ = CloseWindow()
		return nil, nil
	})

	// a second origin, on a random port of 127.0.0.1
	var remote atomic.Value // script for the second origin; set after the server starts
	remote.Store("")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/loaded" {
			pass()
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<!doctype html><body><script>"+remote.Load().(string)+"</script></body>")
	}))
	defer server.Close()

	page := func(body string) fstest.MapFS {
		return fstest.MapFS{"index.html": {Data: []byte("<!doctype html><body>" + body + "</body>")}}
	}
	var opts Options
	switch kind {
	case "csp":
		opts.CSP = "script-src hfd://app/"
		opts.Assets = fstest.MapFS{
			"index.html": {Data: []byte(`<!doctype html><body><script>window.inlineRan = 1</script><script src="app.js"></script></body>`)},
			"app.js":     {Data: []byte(`hfd.call(window.inlineRan ? "fail" : "done", "inline script ran")`)},
		}
	case "token":
		opts.Assets = page(`<script>
const seen = [];
const spy = (v) => { seen.push(v); };
const realStringify = JSON.stringify;
JSON.stringify = (v) => { spy(v); return realStringify(v); };
Object.prototype.toJSON = function () { spy(this); return this; };
window.webkit.messageHandlers.hfd.postMessage = (v) => { spy(v); return Promise.resolve(); };
hfd.call("done", { probe: 1 });
const leaked = window.__HFD_CONFIG || /[0-9a-f]{64}/.test(seen.map((v) => realStringify(v)).join());
if (leaked) hfd.call("fail", "token visible to the page");
</script>`)
	case "devurl":
		remote.Store(`window.hfd && hfd.call("done")`)
		opts.DevURL = server.URL
	case "otherport":
		// allowed: port 1 on the same host. The server's port must get no bridge.
		remote.Store(`if (!window.hfd) fetch("/loaded")`)
		opts.DevURL = server.URL
		opts.AllowOrigins = []string{"http://127.0.0.1:1/*"}
	case "navblocked":
		remote.Store(`fetch("/loaded-foreign")`)
		opts.Assets = page(`<script>location.href = "` + server.URL + `";
setTimeout(() => hfd.call("done"), 1500);</script>`)
	case "navallowed":
		remote.Store(`if (!window.hfd) fetch("/loaded")`)
		opts.AllowNavigation = []string{server.URL + "/*"}
		opts.Assets = page(`<script>location.href = "` + server.URL + `/";</script>`)
	}

	time.AfterFunc(10*time.Second, func() { fmt.Println("timed out"); _ = CloseWindow() })
	if err := Run(opts); err != nil {
		fmt.Println("run:", err)
		return 1
	}
	if !passed {
		return 1
	}
	fmt.Println("SCENARIO OK")
	return 0
}
