package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	"github.com/testinfected/kogg/internal/inspect"
)

func TestDeploymentIsJudgedFromItsReplicaSetsAndItsPods(t *testing.T) {
	g := NewWithT(t)

	kinds := inspect.JudgedFrom(&apps.Deployment{})

	g.Expect(kinds).To(ConsistOf(&apps.ReplicaSet{}, &core.Pod{}))
}
