package directives_test

import (
	"strings"
	"testing"

	"github.com/UnitVectorY-Labs/json2mdplan/internal/diagnostics"
	"github.com/UnitVectorY-Labs/json2mdplan/internal/engine"
	"github.com/UnitVectorY-Labs/json2mdplan/internal/jsondoc"
	"github.com/UnitVectorY-Labs/json2mdplan/internal/plan"
)

func TestTableRenderRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "homogeneous with all scalar types",
			input: `[{"name":"Alice","count":3,"active":true,"extra":null},{"name":"Bob","count":0,"active":false,"extra":"yes"}]`,
			want: strings.Join([]string{
				"| name | count | active | extra |",
				"| --- | --- | --- | --- |",
				"| Alice | 3 | true | null |",
				"| Bob | 0 | false | yes |",
			}, "\n"),
		},
		{
			name:  "heterogeneous objects render empty cells for missing fields",
			input: `[{"name":"Alice","role":"Engineer"},{"name":"Bob","city":"Seattle"}]`,
			want: strings.Join([]string{
				"| name | role | city |",
				"| --- | --- | --- |",
				"| Alice | Engineer |  |",
				"| Bob |  | Seattle |",
			}, "\n"),
		},
		{
			name:  "heterogeneous with empty row",
			input: `[{"name":"Alice"},{}]`,
			want: strings.Join([]string{
				"| name |",
				"| --- |",
				"| Alice |",
				"|  |",
			}, "\n"),
		},
		{
			name:  "pipes and backslashes escaped properly",
			input: `[{"a|b":"x | y","escaped":"a\\|b","double":"a\\\\|b","plain":"C:\\Users\\Alice"}]`,
			want: strings.Join([]string{
				`| a\|b | escaped | double | plain |`,
				`| --- | --- | --- | --- |`,
				`| x \| y | a\\\|b | a\\\\\|b | C:\Users\Alice |`,
			}, "\n"),
		},
		{
			name:  "newlines in values and headers replaced with br",
			input: `[{"col\n1":"line1\nline2","col\r\n2":"a\r\nb\rc","mixed":"top\nleft | right"}]`,
			want: strings.Join([]string{
				`| col<br>1 | col<br>2 | mixed |`,
				`| --- | --- | --- |`,
				`| line1<br>line2 | a<br>b<br>c | top<br>left \| right |`,
			}, "\n"),
		},
		{
			name:  "keys containing slash and tilde",
			input: `[{"price/unit":2.5,"a~b":"val"}]`,
			want: strings.Join([]string{
				"| price/unit | a~b |",
				"| --- | --- |",
				"| 2.5 | val |",
			}, "\n"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, err := jsondoc.Parse([]byte(tc.input))
			if err != nil {
				t.Fatalf("parse input: %v", err)
			}

			generated, err := plan.Generate(root)
			if err != nil {
				t.Fatalf("generate plan: %v", err)
			}

			got, err := engine.Render(root, generated)
			if err != nil {
				t.Fatalf("render: %v", err)
			}

			if got != tc.want {
				t.Fatalf("markdown mismatch\ngot:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestTableExplicitPlans(t *testing.T) {
	t.Run("empty array with valid table plan renders header and separator", func(t *testing.T) {
		root, err := jsondoc.Parse([]byte(`[]`))
		if err != nil {
			t.Fatalf("parse input: %v", err)
		}
		p := &plan.Plan{
			Version: 1,
			Directives: []plan.Directive{
				{
					Op:   "table",
					Path: ".",
					Fields: []plan.Field{
						{Path: "name", Label: "Name | Full"},
						{Path: "role", Label: "Role"},
					},
				},
			},
		}

		got, err := engine.Render(root, p)
		if err != nil {
			t.Fatalf("render: %v", err)
		}
		want := "| Name \\| Full | Role |\n| --- | --- |"
		if got != want {
			t.Fatalf("markdown mismatch\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("nested array path resolves and satisfies coverage", func(t *testing.T) {
		root, err := jsondoc.Parse([]byte(`{"items":[{"name":"Alice","role":"Engineer"},{"name":"Bob"}]}`))
		if err != nil {
			t.Fatalf("parse input: %v", err)
		}
		p := &plan.Plan{
			Version: 1,
			Directives: []plan.Directive{
				{
					Op:   "table",
					Path: "/items",
					Fields: []plan.Field{
						{Path: "name", Label: "Name"},
						{Path: "role", Label: "Role"},
					},
				},
			},
		}

		got, err := engine.Render(root, p)
		if err != nil {
			t.Fatalf("render: %v", err)
		}
		want := "| Name | Role |\n| --- | --- |\n| Alice | Engineer |\n| Bob |  |"
		if got != want {
			t.Fatalf("markdown mismatch\ngot:\n%s\nwant:\n%s", got, want)
		}
	})
}

func TestTableValidationErrors(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		plan     *plan.Plan
		wantCode string
		wantPath string
	}{
		{
			name:  "empty fields list",
			input: `[{"name":"Alice"}]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{Op: "table", Path: ".", Fields: nil},
				},
			},
			wantCode: "invalid_plan",
			wantPath: ".",
		},
		{
			name:  "empty field path on non-empty array",
			input: `[{"name":"Alice"}]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{Op: "table", Path: ".", Fields: []plan.Field{{Path: "", Label: "x"}}},
				},
			},
			wantCode: "invalid_plan",
			wantPath: ".",
		},
		{
			name:  "empty field path validated even on empty array",
			input: `[]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{Op: "table", Path: ".", Fields: []plan.Field{{Path: ".", Label: "x"}}},
				},
			},
			wantCode: "invalid_plan",
			wantPath: ".",
		},
		{
			name:  "non-array target",
			input: `{"name":"Alice"}`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{Op: "table", Path: ".", Fields: []plan.Field{{Path: "name", Label: "name"}}},
				},
			},
			wantCode: "type_mismatch",
			wantPath: ".",
		},
		{
			name:  "non-object array item",
			input: `[{"name":"Alice"},"Bob"]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{Op: "table", Path: ".", Fields: []plan.Field{{Path: "name", Label: "name"}}},
				},
			},
			wantCode: "non_object_item",
			wantPath: ".",
		},
		{
			name:  "field missing from all rows",
			input: `[{"name":"Alice"},{"name":"Bob"}]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{
						Op:   "table",
						Path: ".",
						Fields: []plan.Field{
							{Path: "name", Label: "name"},
							{Path: "department", Label: "department"},
						},
					},
				},
			},
			wantCode: "missing_field",
			wantPath: "department",
		},
		{
			name:  "array of empty objects fails missing_field",
			input: `[{}]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{
						Op:     "table",
						Path:   ".",
						Fields: []plan.Field{{Path: "name", Label: "name"}},
					},
				},
			},
			wantCode: "missing_field",
			wantPath: "name",
		},
		{
			name:  "non-scalar field value",
			input: `[{"name":"Alice","meta":{"age":30}}]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{
						Op:   "table",
						Path: ".",
						Fields: []plan.Field{
							{Path: "name", Label: "name"},
							{Path: "meta", Label: "meta"},
						},
					},
				},
			},
			wantCode: "non_scalar_field",
			wantPath: "meta",
		},
		{
			name:  "cannot descend into scalar in nested field path",
			input: `[{"a":{"b":1}},{"a":"scalar"}]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{
						Op:     "table",
						Path:   ".",
						Fields: []plan.Field{{Path: "a/b", Label: "b"}},
					},
				},
			},
			wantCode: "invalid_path",
			wantPath: "a/b",
		},
		{
			name:  "heterogeneous array missing coverage on omitted field",
			input: `[{"name":"Alice","role":"Engineer"},{"name":"Bob","city":"Seattle"}]`,
			plan: &plan.Plan{
				Version: 1,
				Directives: []plan.Directive{
					{
						Op:   "table",
						Path: ".",
						Fields: []plan.Field{
							{Path: "name", Label: "name"},
							{Path: "role", Label: "role"},
						},
					},
				},
			},
			wantCode: "missing_coverage",
			wantPath: "/1/city",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, err := jsondoc.Parse([]byte(tc.input))
			if err != nil {
				t.Fatalf("parse input: %v", err)
			}

			err = engine.Validate(root, tc.plan)
			if err == nil {
				t.Fatalf("expected error %q, got nil", tc.wantCode)
			}

			diag, ok := err.(*diagnostics.Error)
			if !ok {
				t.Fatalf("expected *diagnostics.Error, got %T: %v", err, err)
			}
			if diag.Code != tc.wantCode || diag.Path != tc.wantPath {
				t.Fatalf("diagnostic mismatch\ngot:  code=%s path=%s message=%s\nwant: code=%s path=%s", diag.Code, diag.Path, diag.Message, tc.wantCode, tc.wantPath)
			}
		})
	}
}
