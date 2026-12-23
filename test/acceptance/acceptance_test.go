//go:build acceptance

// Package acceptance runs the Gherkin fixtures of the specs as acceptance
// tests, with Godog, on the dedicated Kind cluster (ADR-0006).
package acceptance

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cucumber/godog"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// concurrency is how many scenarios run at once. They mostly wait, but CI
// runs the suite on two clusters at the same time, on a small machine.
const concurrency = 4

func TestFixtures(t *testing.T) {
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		t.Fatal("KUBECONFIG is not set: run the acceptance tests with `just acceptance`, on the dedicated Kind cluster")
	}
	c, err := harness.Connect(kubeconfig)
	if err != nil {
		t.Fatal(err)
	}
	fixtures, err := filepath.Glob(filepath.Join("..", "..", "specs", "*", "fixtures"))
	if err != nil {
		t.Fatal(err)
	}

	suite := godog.TestSuite{
		Name: "kogg",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			newScenario(c).register(sc)
		},
		Options: &godog.Options{
			Format:      "pretty",
			Paths:       fixtures,
			Tags:        "~@wip",
			Strict:      true,
			Concurrency: concurrency,
			TestingT:    t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("acceptance tests failed")
	}
}
