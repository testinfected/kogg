package inspect_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	. "github.com/testinfected/kogg/internal/apitest"
	"github.com/testinfected/kogg/internal/inspect"
	. "github.com/testinfected/kogg/internal/mint"
)

func TestNoPodIsOfTheLatestChangeUntilItsDeploymentControllerSeesIt(t *testing.T) {
	g := NewWithT(t)
	deployment := Mint(ADeployment.ThatIs(Unseen))
	replicaSet := Mint(AReplicaSet.ThatIs(OwnedBy(TheSame(deployment))))

	pods := inspect.PodsOfLatestChange(deployment,
		[]apps.ReplicaSet{replicaSet},
		[]core.Pod{Mint(APod.ThatIs(MadeBy(TheSame(replicaSet))))})

	g.Expect(pods).To(BeEmpty())
}

func TestNoPodIsOfTheLatestChangeOfADeploymentRecreatedSinceItsReplicaSetWasMade(t *testing.T) {
	g := NewWithT(t)
	replicaSet := Mint(AReplicaSet)

	pods := inspect.PodsOfLatestChange(Mint(ADeployment.ThatIs(Recreated)),
		[]apps.ReplicaSet{replicaSet},
		[]core.Pod{Mint(APod.ThatIs(MadeBy(TheSame(replicaSet))))})

	g.Expect(pods).To(BeEmpty())
}

func TestNoPodIsOfTheLatestChangeOfADeploymentWithoutRevision(t *testing.T) {
	g := NewWithT(t)
	deployment := Mint(ADeployment.ThatIs(Unrevised))
	replicaSet := Mint(AReplicaSet.ThatIs(OwnedBy(TheSame(deployment))))

	pods := inspect.PodsOfLatestChange(deployment,
		[]apps.ReplicaSet{replicaSet},
		[]core.Pod{Mint(APod.ThatIs(MadeBy(TheSame(replicaSet))))})

	g.Expect(pods).To(BeEmpty())
}

func TestNoPodIsOfTheLatestChangeUntilItsReplicaSetIsCached(t *testing.T) {
	g := NewWithT(t)

	pods := inspect.PodsOfLatestChange(Mint(ADeployment), nil, []core.Pod{Mint(APod)})

	g.Expect(pods).To(BeEmpty())
}
