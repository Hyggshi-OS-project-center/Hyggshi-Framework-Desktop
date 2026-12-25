package hfd

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
)

// Handler runs when JS calls hfd.call(name, args).
//
// `args` is the raw JSON of the payload (the string "null" when JS passes nothing).
// The return value is marshaled via json.Marshal and sent back to JS;
// a non-nil error rejects the JS-side Promise with that error message.
type Handler func(args string) (any, error)

// ipcRequest is the JSON envelope sent from the JS runtime for every call.
type ipcRequest struct {
	Name  string          `json:"name"`
	Args  json.RawMessage `json:"args"`
	Token string          `json:"token"` // security layer 3 — per-launch capability
}

// ── Handler registry ─────────────────────────────────────────────────────

var (
	regMu sync.RWMutex
	reg   = map[string]Handler{}
)

// Bind registers (or overwrites) the handler for `name`.
// Must be called before Run; changing the handler while running is still valid.
func Bind(name string, h Handler) {
	regMu.Lock()
	reg[name] = h
	regMu.Unlock()
}

// lookupHandler returns the handler for `name` and whether it exists.
func lookupHandler(name string) (Handler, bool) {
	regMu.RLock()
	h, ok := reg[name]
	regMu.RUnlock()
	return h, ok
}

// ── Typed bindings ───────────────────────────────────────────────────────

// typedEntry records one BindTyped registration for TS codegen.
type typedEntry struct {
	Name string
	In   reflect.Type
	Out  reflect.Type
}

var (
	typedMu      sync.Mutex
	typedEntries []typedEntry
)

// BindTyped registers a handler with explicit input/output types — the heart
// of the codegen pipeline.
//
// Example:
//
//	type GreetArgs struct{ Name string `json:"name"` }
//	type GreetResult struct{ Message string `json:"message"` }
//
//	func (a *App) Greet(args GreetArgs) (GreetResult, error) { … }
//
//	hfd.BindTyped("Greet", app.Greet)
//
// The CLI (`hfd bindings`) reads this metadata via reflect to generate
// type-safe bindings.d.ts for the TS side. The JSON payload is automatically
// unmarshaled into In.
func BindTyped[In any, Out any](name string, fn func(In) (Out, error)) {
	Bind(name, func(args string) (any, error) {
		var in In
		if len(args) > 0 && args != "null" {
			if err := json.Unmarshal([]byte(args), &in); err != nil {
				return nil, fmt.Errorf("hfd: argument of %q has the wrong type: %w", name, err)
			}
		}
		return fn(in)
	})
	typedMu.Lock()
	typedEntries = append(typedEntries, typedEntry{
		Name: name,
		In:   reflect.TypeFor[In](),
		Out:  reflect.TypeFor[Out](),
	})
	typedMu.Unlock()
}

// argsOrNull returns the raw JSON args as a string, defaulting to "null".
func argsOrNull(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "null"
	}
	return string(raw)
}
