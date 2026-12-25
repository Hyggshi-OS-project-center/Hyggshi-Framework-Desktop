package hfd

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"sync"
)

// assetMIME maps file extensions to MIME types for the hfd:// scheme.
var assetMIME = map[string]string{
	".html":  "text/html; charset=utf-8",
	".htm":   "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".ico":   "image/x-icon",
	".txt":   "text/plain; charset=utf-8",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
	".wasm":  "application/wasm",
	".xml":   "application/xml",
}

// mimeFor returns the MIME type for a file name based on its extension.
func mimeFor(name string) string {
	if m, ok := assetMIME[strings.ToLower(path.Ext(name))]; ok {
		return m
	}
	return "application/octet-stream"
}

// resolveAssetPath validates and normalizes a URI path for the hfd:// scheme.
// Returns the cleaned path and true if valid, or ("", false) for blocked paths.
func resolveAssetPath(uriPath string) (string, bool) {
	name := strings.TrimPrefix(uriPath, "/")
	if name == "" {
		name = "index.html"
	}
	if strings.Contains(name, "..") {
		return "", false
	}
	return name, true
}

var embedSubOnce sync.Once

// readAsset reads a file from the Assets FS. For developer convenience:
// when the FS looks like a raw embed.FS (frontend/dist prefix present), it
// falls back to that layout and prints a one-time hint.
func readAsset(fsys fs.FS, name string) ([]byte, error) {
	f, err := fsys.Open(name)
	if err != nil {
		if f2, err2 := fsys.Open("frontend/dist/" + name); err2 == nil {
			embedSubOnce.Do(func() {
				fmt.Fprintln(os.Stderr,
					"hfd [hint]: serving Assets as frontend/dist/<name> — "+
						"wrap your embed.FS with fs.Sub(distFS, \"frontend/dist\")")
			})
			defer f2.Close()
			return io.ReadAll(f2)
		}
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// defaultIndexHTML is shown when no Assets are configured.
const defaultIndexHTML = `<!doctype html>
<html><head><meta charset="utf-8"><title>HFD</title>
<style>body{font-family:system-ui,sans-serif;background:#16181d;color:#e8e9ec;display:grid;place-items:center;height:100vh;margin:0}code{background:#24272e;padding:2px 6px;border-radius:4px}</style>
</head><body><div><h1>HFD is running</h1><p>This is the default index page — configure <code>Options.Assets</code> to load your app.</p></div></body></html>`
