// Package testenv starts the API server of the envtest tests, with
// Kogg's CRDs installed (ADR-0006).
package testenv

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

// Start starts an API server and etcd, with Kogg's CRDs installed, and
// returns how to reach and stop them.
func Start() (*rest.Config, func(), error) {
	binaries, err := binaries()
	if err != nil {
		return nil, nil, err
	}
	env := &envtest.Environment{
		BinaryAssetsDirectory: binaries,
		CRDDirectoryPaths:     []string{crds()},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := env.Start()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start envtest: %w", err)
	}
	return cfg, func() { _ = env.Stop() }, nil
}

// binaries returns the directory of the API server and etcd: the one `just
// test` gives, or the one it installed, for tests run from an IDE.
func binaries() (string, error) {
	if given := os.Getenv("KUBEBUILDER_ASSETS"); given != "" {
		return given, nil
	}
	return installedIn(inRepository("bin", "k8s"))
}

// installedIn returns the directory of the only version of the binaries
// installed in dir. It fails when there is none, or several to choose from.
func installedIn(dir string) (string, error) {
	versions, err := os.ReadDir(dir)
	if err != nil || len(versions) == 0 {
		return "", fmt.Errorf("couldn't find binaries in %s; run `just test` first to install them", dir)
	}
	if len(versions) > 1 {
		return "", fmt.Errorf("several versions of the binaries in %s: %s; remove the old ones, or run `just test`",
			dir, strings.Join(names(versions), ", "))
	}
	return filepath.Join(dir, versions[0].Name()), nil
}

// names returns the names of the entries of a directory.
func names(entries []os.DirEntry) []string {
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// crds returns the directory of the generated CRDs.
func crds() string {
	return inRepository("config", "crd")
}

// inRepository returns a path of the repository, whichever package the tests
// run from.
func inRepository(path ...string) string {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	return filepath.Join(root, filepath.Join(path...))
}
