package plan

import (
	"reflect"
	"testing"

	"github.com/UnitVectorY-Labs/json2mdplan/internal/jsondoc"
)

func TestGenerateTablePlans(t *testing.T) {
	t.Run("homogeneous array of objects", func(t *testing.T) {
		root, err := jsondoc.Parse([]byte(`[{"name":"Alice","role":"Engineer"},{"name":"Bob","role":"Designer"}]`))
		if err != nil {
			t.Fatalf("parse input: %v", err)
		}

		got, err := Generate(root)
		if err != nil {
			t.Fatalf("generate plan: %v", err)
		}

		want := &Plan{
			Version: 1,
			Directives: []Directive{
				{
					Op:   "table",
					Path: ".",
					Fields: []Field{
						{Path: "name", Label: "name"},
						{Path: "role", Label: "role"},
					},
				},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("plan mismatch\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("heterogeneous array preserves first-appearance order", func(t *testing.T) {
		root, err := jsondoc.Parse([]byte(`[{"name":"Alice","role":"Engineer"},{"name":"Bob","city":"Seattle"},{"role":"Manager","active":true}]`))
		if err != nil {
			t.Fatalf("parse input: %v", err)
		}

		got, err := Generate(root)
		if err != nil {
			t.Fatalf("generate plan: %v", err)
		}

		wantFields := []Field{
			{Path: "name", Label: "name"},
			{Path: "role", Label: "role"},
			{Path: "city", Label: "city"},
			{Path: "active", Label: "active"},
		}
		if len(got.Directives) != 1 || got.Directives[0].Op != "table" {
			t.Fatalf("expected single table directive, got %#v", got.Directives)
		}
		if !reflect.DeepEqual(got.Directives[0].Fields, wantFields) {
			t.Fatalf("fields mismatch\ngot:  %#v\nwant: %#v", got.Directives[0].Fields, wantFields)
		}
	})

	t.Run("array containing empty object and populated object", func(t *testing.T) {
		root, err := jsondoc.Parse([]byte(`[{},{"name":"Alice"}]`))
		if err != nil {
			t.Fatalf("parse input: %v", err)
		}

		got, err := Generate(root)
		if err != nil {
			t.Fatalf("generate plan: %v", err)
		}

		wantFields := []Field{{Path: "name", Label: "name"}}
		if len(got.Directives) != 1 || got.Directives[0].Op != "table" || !reflect.DeepEqual(got.Directives[0].Fields, wantFields) {
			t.Fatalf("unexpected plan: %#v", got)
		}
	})

	t.Run("keys with slash and tilde are escaped in path", func(t *testing.T) {
		root, err := jsondoc.Parse([]byte(`[{"price/unit":10,"a~b":"ok"}]`))
		if err != nil {
			t.Fatalf("parse input: %v", err)
		}

		got, err := Generate(root)
		if err != nil {
			t.Fatalf("generate plan: %v", err)
		}

		wantFields := []Field{
			{Path: "price~1unit", Label: "price/unit"},
			{Path: "a~0b", Label: "a~b"},
		}
		if len(got.Directives) != 1 || !reflect.DeepEqual(got.Directives[0].Fields, wantFields) {
			t.Fatalf("fields mismatch\ngot:  %#v\nwant: %#v", got.Directives[0].Fields, wantFields)
		}
	})

	t.Run("empty array produces bullet_list", func(t *testing.T) {
		root, err := jsondoc.Parse([]byte(`[]`))
		if err != nil {
			t.Fatalf("parse input: %v", err)
		}

		got, err := Generate(root)
		if err != nil {
			t.Fatalf("generate plan: %v", err)
		}
		if len(got.Directives) != 1 || got.Directives[0].Op != "bullet_list" {
			t.Fatalf("expected bullet_list for empty array, got %#v", got)
		}
	})
}

func TestGenerateUnsupportedArrays(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
	}{
		{"single empty object", `[{}]`},
		{"multiple empty objects", `[{},{}]`},
		{"mixed scalar and object", `["a",{"name":"Alice"}]`},
		{"nested object field", `[{"name":"Alice","meta":{"age":30}}]`},
		{"nested array field", `[{"name":"Alice","tags":["go"]}]`},
		{"array of arrays", `[[1,2],[3,4]]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := jsondoc.Parse([]byte(tc.input))
			if err != nil {
				t.Fatalf("parse input: %v", err)
			}

			if got, err := Generate(root); err == nil {
				t.Fatalf("expected error for %s, got plan %#v", tc.input, got)
			}
		})
	}
}
