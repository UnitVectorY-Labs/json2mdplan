package directives

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/UnitVectorY-Labs/json2mdplan/internal/diagnostics"
	"github.com/UnitVectorY-Labs/json2mdplan/internal/jsondoc"
	"github.com/UnitVectorY-Labs/json2mdplan/internal/plan"
)

type tableHandler struct{}

func (tableHandler) Execute(root *jsondoc.Node, directiveIndex int, directive plan.Directive) (*Result, error) {
	if len(directive.Fields) == 0 {
		return nil, unexpectedPlanShape(directiveIndex, directive.Path, directive.Op, "fields must not be empty")
	}

	target, absolutePath, err := requirePath(root, directiveIndex, directive.Path, jsondoc.Array, directive.Op)
	if err != nil {
		return nil, err
	}
	targetTokens, err := jsondoc.PointerTokens(absolutePath)
	if err != nil {
		return nil, err
	}

	// Validate field paths and build header row
	headers := make([]string, 0, len(directive.Fields))
	for _, field := range directive.Fields {
		if field.Path == "" || field.Path == "." {
			return nil, unexpectedPlanShape(directiveIndex, directive.Path, directive.Op, "field paths must not be empty")
		}
		headers = append(headers, escapeTableCell(field.Label))
	}

	lines := make([]string, 0, len(target.Array)+2)
	lines = append(lines, "| "+strings.Join(headers, " | ")+" |")

	separators := make([]string, 0, len(directive.Fields))
	for range directive.Fields {
		separators = append(separators, "---")
	}
	lines = append(lines, "| "+strings.Join(separators, " | ")+" |")

	consumed := make([]string, 0, len(target.Array)*len(directive.Fields))
	fieldMatched := make([]bool, len(directive.Fields))

	for rowIndex, item := range target.Array {
		if item.Kind != jsondoc.Object {
			return nil, diagnostics.New(
				"non_object_item",
				directiveIndex,
				directive.Path,
				"directive %q requires all array items at path %q to be objects",
				directive.Op,
				displayPath(directive.Path),
			)
		}

		rowTokens := make([]string, len(targetTokens)+1)
		copy(rowTokens, targetTokens)
		rowTokens[len(targetTokens)] = strconv.Itoa(rowIndex)

		cells := make([]string, 0, len(directive.Fields))
		for fieldIndex, field := range directive.Fields {
			node, fieldAbsPath, err := jsondoc.Resolve(root, item, rowTokens, field.Path)
			if err != nil {
				if errors.Is(err, jsondoc.ErrFieldNotFound) {
					cells = append(cells, "")
					continue
				}
				return nil, diagnostics.New(
					"invalid_path",
					directiveIndex,
					field.Path,
					"field path %q could not be resolved: %s",
					field.Path,
					err.Error(),
				)
			}
			if !node.IsScalar() {
				return nil, nonScalarFieldError(directiveIndex, field.Path)
			}

			value, err := node.FormatScalar()
			if err != nil {
				return nil, err
			}

			fieldMatched[fieldIndex] = true
			cells = append(cells, escapeTableCell(value))
			consumed = append(consumed, fieldAbsPath)
		}

		lines = append(lines, fmt.Sprintf("| %s |", strings.Join(cells, " | ")))
	}

	if len(target.Array) > 0 {
		for fieldIndex, field := range directive.Fields {
			if !fieldMatched[fieldIndex] {
				return nil, missingFieldError(directiveIndex, field.Path)
			}
		}
	}

	return &Result{
		Lines:    lines,
		Consumed: consumed,
	}, nil
}

func escapeTableCell(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "<br>")
	value = strings.ReplaceAll(value, "\n", "<br>")
	value = strings.ReplaceAll(value, "\r", "<br>")

	if !strings.Contains(value, "|") {
		return value
	}

	var b strings.Builder
	b.Grow(len(value) + 4)
	backslashes := 0
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\\':
			backslashes++
			b.WriteByte('\\')
		case '|':
			for range backslashes {
				b.WriteByte('\\')
			}
			b.WriteString(`\|`)
			backslashes = 0
		default:
			backslashes = 0
			b.WriteByte(value[i])
		}
	}

	return b.String()
}
