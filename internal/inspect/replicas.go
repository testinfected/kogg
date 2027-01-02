package inspect

import "fmt"

// desiredReplicas returns the replicas a resource asks for, from those of its
// spec: one when left out, as Kubernetes defaults it.
func desiredReplicas(asked *int32) int32 {
	if asked == nil {
		return 1
	}
	return *asked
}

// replicas shows replicas as ready over desired.
func replicas(ready, desired int32) string {
	return fmt.Sprintf("%d/%d", ready, desired)
}

// replicasReady says how many of the desired replicas are ready.
func replicasReady(ready, desired int32) string {
	return fmt.Sprintf("%d of %d replicas ready", ready, desired)
}

// replicasWord returns "replica" for one, "replicas" otherwise.
func replicasWord(n int32) string {
	if n == 1 {
		return "replica"
	}
	return "replicas"
}
