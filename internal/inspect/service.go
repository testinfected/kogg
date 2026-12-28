package inspect

import (
	"fmt"

	core "k8s.io/api/core/v1"
)

// Service inspects the Service. It is ready as soon as it exists, and its
// observations are the address it answers to inside the cluster.
func Service(s *core.Service) Inspection {
	return Inspection{
		Ready:        true,
		Observations: map[string]string{"address": address(s)},
	}
}

// address returns the name the Service answers to inside the cluster.
func address(s *core.Service) string {
	return fmt.Sprintf("%s.%s.svc.cluster.local", s.Name, s.Namespace)
}
