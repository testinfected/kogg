package inspect

import "regexp"

// rewrite turns what a part of Kubernetes says, such as the kubelet or the
// API server, into Kogg's words.
type rewrite struct {
	said *regexp.Regexp // what Kubernetes says, with captures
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

// rewrites are the wordings Kogg recognises in what Kubernetes says of one
// cause, tried in order.
type rewrites []rewrite

// rewrite returns the message in Kogg's words, by the first rewrite that
// recognises it, or as is when none does.
func (rs rewrites) rewrite(message string) string {
	for _, r := range rs {
		if says, recognised := r.apply(message); recognised {
			return says
		}
	}
	return message
}
