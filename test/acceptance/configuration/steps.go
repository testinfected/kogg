//go:build acceptance

// Package configuration holds the acceptance steps on the Secrets and the
// ConfigMaps a component takes values from.
package configuration

import (
	"context"

	"github.com/cucumber/godog"
	core "k8s.io/api/core/v1"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// Steps are the steps on Secrets and ConfigMaps.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the Secret "([^"]*)" (?:with|is created with):$`, s.createSecret)
	sc.Step(`^the ConfigMap "([^"]*)" with:$`, s.createConfigMap)
}

// createSecret creates a Secret with the keys and values of a table.
func (s Steps) createSecret(ctx context.Context, name string, table *godog.Table) error {
	values, err := readValues(table)
	if err != nil {
		return err
	}
	return s.Client.Create(ctx, &core.Secret{Namespace: s.Namespace, Name: name, StringData: values})
}

// createConfigMap creates a ConfigMap with the keys and values of a table.
func (s Steps) createConfigMap(ctx context.Context, name string, table *godog.Table) error {
	values, err := readValues(table)
	if err != nil {
		return err
	}
	return s.Client.Create(ctx, &core.ConfigMap{Namespace: s.Namespace, Name: name, Data: values})
}

// readValues reads a table of keys and values.
func readValues(table *godog.Table) (map[string]string, error) {
	t, err := harness.ReadTable(table)
	if err != nil {
		return nil, err
	}
	if err := t.OnlyColumns(isKeyOrValue); err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, row := range t.Rows {
		values[row["key"]] = row["value"]
	}
	return values, nil
}

func isKeyOrValue(column string) bool {
	return column == "key" || column == "value"
}
