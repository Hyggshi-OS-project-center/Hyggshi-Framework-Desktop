//go:build linux

package hfd

// Integration tests against a real GTK window. They need a display; in CI:
//
//	xvfb-run -a go test -race ./...
//
// Run may only be called once per process, so each scenario re-executes the test
// binary as a child. A child that freezes is killed by the parent's timeout.

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const scenarioEnv = "HFD_TEST_SCENARIO"

func TestMain(m *testing.M) {
	if name := os.Getenv(scenarioEnv); name != "" {
		os.Exit(runScenario(name))
	}
	os.Exit(m.Run())
}

// A burst of IPC calls plus asset requests must not freeze the GTK thread.
func TestIPCFloodDoesNotFreeze(t *testing.T) { expectScenario(t, "flood") }

// Events emitted much faster than the UI consumes them: none lost, order kept.
func TestEmitFloodKeepsOrder(t *testing.T) { expectScenario(t, "emit") }

// IPC and events keep flowing while a native dialog is open, and closing the
// app with that dialog still open makes Run return.
func TestIPCWhileDialogOpen(t *testing.T) {
	for _, kind := range []string{"message", "openfile", "savefile"} {
		t.Run(kind, func(t *testing.T) { expectScenario(t, "dialog-"+kind) })
	}
}

func expectScenario(t *testing.T, name string) {
	t.Helper()
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("needs a display (use xvfb-run)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), scenarioEnv+"="+name)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.WaitDelay = 2 * time.Second
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("scenario %q froze (killed after 30s)\n%s", name, out.String())
	}
	if err != nil || !strings.Contains(out.String(), "SCENARIO OK") {
		t.Fatalf("scenario %q failed: %v\n%s", name, err, out.String())
	}
}

const testPageHead = `<!doctype html><html><head></head><body><script>
const fail = (m) => hfd.call("fail", String(m));
window.onerror = (m) => { fail(m); };
`

func runScenario(name string) int {
	if kind, ok := strings.CutPrefix(name, "sec-"); ok {
		return runSecurityScenario(kind)
	}
	scripts := map[string]string{
		// 3000 rejected calls (unknown handler) and 200 asset requests at once.
		"flood": `
const calls = [];
for (let i = 0; i < 3000; i++) calls.push(hfd.call("nope").then(() => 0, () => 1));
for (let i = 0; i < 200; i++) new Image().src = "missing" + i + ".png";
Promise.all(calls).then((r) => hfd.call("done", r.reduce((a, b) => a + b, 0)));`,
		"emit": `
let next = 0;
hfd.on("n", (v) => {
	if (v !== next) fail("got event " + v + ", want " + next);
	if (++next === 5000) hfd.call("done", next);
});
hfd.call("start");`,
		"dialog": `
let ticked;
const tick = new Promise((r) => { ticked = r; });
hfd.on("tick", () => ticked());
hfd.call("dialog").catch(() => {});
setTimeout(async () => {
	for (let i = 0; i < 500; i++) await hfd.call("echo");
	await hfd.call("start");
	await tick;
	hfd.call("done", 500);
}, 500);`,
	}
	want := map[string]int{"flood": 3000, "emit": 5000, "dialog": 500}
	name, dialogKind, _ := strings.Cut(name, "-")

	ok := false
	Bind("fail", func(a string) (any, error) {
		fmt.Println("JS failure:", a)
		_ = CloseWindow()
		return nil, nil
	})
	Bind("done", func(a string) (any, error) {
		n, _ := strconv.Atoi(a)
		ok = n == want[name]
		if !ok {
			fmt.Printf("done(%s), want %d\n", a, want[name])
		}
		_ = CloseWindow()
		return nil, nil
	})
	Bind("echo", func(string) (any, error) { return 1, nil })
	Bind("dialog", func(string) (any, error) {
		var err error
		switch dialogKind {
		case "openfile":
			_, _, err = OpenFileDialog(FileDialogOptions{Title: "test"})
		case "savefile":
			_, _, err = SaveFileDialog(FileDialogOptions{Title: "test"})
		default:
			_, err = ShowMessage(MessageDialogOptions{Title: "test", Message: "stays open"})
		}
		return nil, err
	})
	Bind("start", func(string) (any, error) {
		if name == "dialog" {
			return nil, Emit("tick", 1)
		}
		go func() {
			for i := range 5000 {
				if err := Emit("n", i); err != nil {
					fmt.Println("emit:", err)
					return
				}
			}
		}()
		return nil, nil
	})

	page := testPageHead + scripts[name] + "\n</script></body></html>"
	if err := Run(Options{Assets: fstest.MapFS{"index.html": {Data: []byte(page)}}}); err != nil {
		fmt.Println("run:", err)
		return 1
	}
	if !ok {
		return 1
	}
	fmt.Println("SCENARIO OK")
	return 0
}
