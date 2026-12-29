package inspect

import (
	"fmt"
	"regexp"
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
		return imagePullFailure(status.Image)
	}
	if misconfigured(waiting.Reason) {
		return misconfigurationFailure(waiting.Message)
	}
	return ""
}

// cantPullImage tells whether a container that waits for that reason does
// so because its image can't be pulled.
func cantPullImage(reason string) bool {
	return slices.Contains(imagePullFailures, reason)
}

// imagePullFailure says that the image can't be pulled.
func imagePullFailure(image string) string {
	return fmt.Sprintf("image \"%s\" can't be pulled", image)
}

// imagePullFailures are the reasons a container waits for when its image
// can't be pulled: the first failure, the wait before the next try, and a
// name that isn't an image's.
var imagePullFailures = []string{"ErrImagePull", "ImagePullBackOff", "InvalidImageName"}

// misconfigured tells whether a container that waits for that reason does so
// because its settings can't be given to it, such as a missing Secret.
func misconfigured(reason string) bool {
	return reason == "CreateContainerConfigError"
}

// misconfigurationFailure says what settings a container misses, in Kogg's
// words when a rewrite recognises the kubelet's message, or as the kubelet
// says it.
func misconfigurationFailure(message string) string {
	for _, r := range missingSettings {
		if failure, recognised := r.apply(message); recognised {
			return failure
		}
	}
	return message
}

// missingSettings rewrite what the kubelet says when a Secret, a ConfigMap
// or one of their keys that a container takes values from doesn't exist.
var missingSettings = []rewrite{
	{regexp.MustCompile(`^secret "([^"]+)" not found$`), `Secret "${1}" not found`},
	{regexp.MustCompile(`^configmap "([^"]+)" not found$`), `ConfigMap "${1}" not found`},
	{regexp.MustCompile(`^couldn't find key (\S+) in (Secret|ConfigMap) [^/]+/(.+)$`), `key "${1}" not found in ${2} "${3}"`},
}

// rewrite turns what the kubelet says into Kogg's words.
type rewrite struct {
	said *regexp.Regexp // what the kubelet says, with captures
	says string         // what Kogg says, with ${1}, ${2}…
}

// apply returns what Kogg says in place of msg, and whether r recognises
// msg; what it returns means nothing when it doesn't.
func (r rewrite) apply(msg string) (string, bool) {
	match := r.said.FindStringSubmatchIndex(msg)
	if match == nil {
		return "", false
	}
	return string(r.said.ExpandString(nil, r.says, msg, match)), true
}
