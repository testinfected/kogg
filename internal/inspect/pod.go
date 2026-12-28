package inspect

import (
	"fmt"
	"slices"

	core "k8s.io/api/core/v1"
)

// causeOf says why the pods don't run: the cause of the first pod that has
// one, or none.
func causeOf(pods []core.Pod) string {
	for _, p := range pods {
		if cause := podCause(p); cause != "" {
			return cause
		}
	}
	return ""
}

// podCause says why the pod doesn't run: the cause of its first container
// that waits for something wrong, or none.
func podCause(p core.Pod) string {
	for _, status := range p.Status.ContainerStatuses {
		if cause := waitingCause(status); cause != "" {
			return cause
		}
	}
	return ""
}

// waitingCause says why the container waits to run, when it waits for
// something wrong, or gives no cause.
func waitingCause(status core.ContainerStatus) string {
	waiting := status.State.Waiting
	if waiting == nil {
		return ""
	}
	if cantPullImage(waiting.Reason) {
		return fmt.Sprintf("image \"%s\" can't be pulled", status.Image)
	}
	return ""
}

// imagePullFailures are the reasons a container waits for when its image
// can't be pulled: the first failure, the wait before the next try, and a
// name that isn't an image's.
var imagePullFailures = []string{"ErrImagePull", "ImagePullBackOff", "InvalidImageName"}

// cantPullImage tells whether a container that waits for that reason does
// so because its image can't be pulled.
func cantPullImage(reason string) bool {
	return slices.Contains(imagePullFailures, reason)
}
