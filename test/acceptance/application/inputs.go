//go:build acceptance

package application

import (
	"fmt"
	"strconv"

	"github.com/cucumber/godog"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// inputs are the components a table of a Given or When step describes, one
// per row: the name and type of a component, and its properties in the
// other columns. An empty cell leaves its property out.
type inputs struct {
	harness.Table
}

// property is the property of a component a column sets, and how it reads
// the cell.
type property struct {
	name string
	read func(cell string) (any, error)
}

// properties are the columns of the properties of a component.
var properties = map[string]property{
	"image":    {"image", text},
	"replicas": {"replicas", number},
	"port":     {"ports", onePort},
}

func newInputs(table *godog.Table) (inputs, error) {
	t, err := harness.ReadTable(table)
	if err != nil {
		return inputs{}, err
	}
	err = t.OnlyColumns(func(c string) bool {
		_, isProperty := properties[c]
		return c == "name" || c == "type" || isProperty
	})
	if err != nil {
		return inputs{}, fmt.Errorf("table of components: %w", err)
	}
	return inputs{t}, nil
}

// names returns the names of the components of the table.
func (e inputs) names() []string {
	names := make([]string, 0, len(e.Rows))
	for _, row := range e.Rows {
		names = append(names, row["name"])
	}
	return names
}

// components returns the components of the table, as plain YAML.
func (e inputs) components() ([]any, error) {
	components := make([]any, 0, len(e.Rows))
	for _, row := range e.Rows {
		component, err := componentOf(row)
		if err != nil {
			return nil, err
		}
		components = append(components, component)
	}
	return components, nil
}

// componentOf returns the component of a row.
func componentOf(row map[string]string) (map[string]any, error) {
	component := map[string]any{"name": row["name"], "type": row["type"]}
	props := map[string]any{}
	for column, p := range properties {
		cell := row[column]
		if cell == "" {
			continue
		}
		value, err := p.read(cell)
		if err != nil {
			return nil, fmt.Errorf("component %q, %s: %w", row["name"], column, err)
		}
		props[p.name] = value
	}
	component["properties"] = props
	return component, nil
}

// onePort reads a port number as the one port of a component.
func onePort(value string) (any, error) {
	n, err := number(value)
	if err != nil {
		return nil, err
	}
	return []any{map[string]any{"port": n}}, nil
}

func text(value string) (any, error) {
	return value, nil
}

func number(value string) (any, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return nil, fmt.Errorf("%q isn't a number", value)
	}
	return n, nil
}
