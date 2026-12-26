package testenv

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/gomega"
)

func TestTheOnlyInstalledVersionIsUsed(t *testing.T) {
	g := NewWithT(t)
	dir := t.TempDir()
	install(t, dir, "1.37.0-linux-amd64")

	g.Expect(installedIn(dir)).To(Equal(filepath.Join(dir, "1.37.0-linux-amd64")))
}

func TestNoInstalledVersionIsAnError(t *testing.T) {
	g := NewWithT(t)
	neverCreated := filepath.Join(t.TempDir(), "k8s")

	_, err := installedIn(neverCreated)

	g.Expect(err).To(MatchError(ContainSubstring("just test")))
}

func TestSeveralInstalledVersionsAreAnError(t *testing.T) {
	g := NewWithT(t)
	dir := t.TempDir()
	install(t, dir, "1.36.0-linux-amd64")
	install(t, dir, "1.37.0-linux-amd64")

	_, err := installedIn(dir)

	g.Expect(err).To(MatchError(ContainSubstring("just test")))
}

// install creates the directory of a version of the binaries in dir.
func install(t *testing.T, dir, version string) {
	t.Helper()
	NewWithT(t).Expect(os.Mkdir(filepath.Join(dir, version), 0o755)).To(Succeed())
}
