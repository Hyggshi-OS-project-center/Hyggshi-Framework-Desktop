package hfd

// Codegen: builds the JSON schema from BindTyped registrations so the CLI
// can emit type-safe bindings.d.ts. Run via: HFD_CODEGEN=bindings go run .

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"
)

var timeType = reflect.TypeOf(time.Time{})

// ── Schema wire format ───────────────────────────────────────────────────
// Shared with cli/ts/ts-emitter.ts — if you change the format here,
// change it there too.

type schemaNode struct {
	Kind   string        `json:"kind"`             // struct|array|map|ptr|string|number|bool|any|cyclic
	Name   string        `json:"name,omitempty"`   // Go type name
	Pkg    string        `json:"pkg,omitempty"`    // package path
	Elem   *schemaNode   `json:"elem,omitempty"`   // array/ptr
	Key    *schemaNode   `json:"key,omitempty"`    // map
	Val    *schemaNode   `json:"val,omitempty"`    // map
	Fields []schemaField `json:"fields,omitempty"` // struct
}

type schemaField struct {
	Name string      `json:"name"`
	Type *schemaNode `json:"type"`
}

type bindingSchema struct {
	Name string      `json:"name"`
	In   *schemaNode `json:"in"`
	Out  *schemaNode `json:"out"`
}

type bindingsSchema struct {
	Bindings []bindingSchema `json:"bindings"`
}

// buildBindingsSchema collects all BindTyped registrations and serializes
// them as JSON to stdout for the CLI to consume.
func buildBindingsSchema() []byte {
	typedMu.Lock()
	entries := make([]typedEntry, len(typedEntries))
	copy(entries, typedEntries)
	typedMu.Unlock()

	s := bindingsSchema{}
	for _, e := range entries {
		seen := map[reflect.Type]bool{}
		s.Bindings = append(s.Bindings, bindingSchema{
			Name: e.Name,
			In:   walkSchemaType(e.In, seen),
			Out:  walkSchemaType(e.Out, seen),
		})
	}

	data, err := json.Marshal(s)
	if err != nil {
		return []byte(fmt.Sprintf(`{"error":%q}`, err.Error()))
	}
	return append(data, '\n')
}

// walkSchemaType converts a reflect.Type into a schemaNode graph.
// `seen` prevents infinite recursion on self-referencing structs.
func walkSchemaType(t reflect.Type, seen map[reflect.Type]bool) *schemaNode {
	switch t.Kind() {
	case reflect.Struct:
		if t == timeType {
			return &schemaNode{Kind: "string", Name: "Time", Pkg: "time"}
		}
		n := &schemaNode{Kind: "struct", Name: t.Name(), Pkg: t.PkgPath()}
		if seen[t] && n.Name != "" {
			return &schemaNode{Kind: "cyclic", Name: n.Name, Pkg: n.Pkg}
		}
		seen[t] = true
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			// embedded struct (no json tag) → promote fields
			if f.Anonymous && f.Tag.Get("json") == "" && f.Type.Kind() == reflect.Struct {
				inner := walkSchemaType(f.Type, seen)
				n.Fields = append(n.Fields, inner.Fields...)
				continue
			}
			name := f.Name
			if tag, ok := f.Tag.Lookup("json"); ok {
				name = parseJSONName(tag, f.Name)
				if name == "" { // json:"-" → skip
					continue
				}
			}
			n.Fields = append(n.Fields, schemaField{
				Name: name,
				Type: walkSchemaType(f.Type, seen),
			})
		}
		return n

	case reflect.Pointer:
		return &schemaNode{Kind: "ptr", Elem: walkSchemaType(t.Elem(), seen)}

	case reflect.Slice, reflect.Array:
		return &schemaNode{Kind: "array", Elem: walkSchemaType(t.Elem(), seen)}

	case reflect.Map:
		return &schemaNode{
			Kind: "map",
			Key:  walkSchemaType(t.Key(), seen),
			Val:  walkSchemaType(t.Elem(), seen),
		}

	case reflect.String:
		if t.Name() != "" && t.PkgPath() != "" {
			return &schemaNode{Kind: "string", Name: t.Name(), Pkg: t.PkgPath()}
		}
		return &schemaNode{Kind: "string"}

	case reflect.Bool:
		if t.Name() != "" && t.PkgPath() != "" {
			return &schemaNode{Kind: "bool", Name: t.Name(), Pkg: t.PkgPath()}
		}
		return &schemaNode{Kind: "bool"}

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Uintptr, reflect.Float32, reflect.Float64:
		if t.Name() != "" && t.PkgPath() != "" {
			return &schemaNode{Kind: "number", Name: t.Name(), Pkg: t.PkgPath()}
		}
		return &schemaNode{Kind: "number"}

	case reflect.Interface:
		return &schemaNode{Kind: "any"}

	default: // chan, func, complex… cannot be mapped through JSON
		return &schemaNode{Kind: "any", Name: t.Name(), Pkg: t.PkgPath()}
	}
}

// parseJSONName extracts the field name from a json struct tag.
func parseJSONName(tag, fallback string) string {
	for i := 0; i < len(tag); i++ {
		if tag[i] == ',' {
			tag = tag[:i]
			break
		}
	}
	if tag == "" {
		return fallback
	}
	if tag == "-" {
		return ""
	}
	return tag
}
