# Reference

* [KubeVela features](kubevela-features.md) - What KubeVela (master, 1.12 pre-release) and the OAM spec offer, by area, marking what ships, what is new in 1.12, what is behind a feature gate and what is only proposed: a reference for deciding what Kogg keeps, changes or drops.
* [Kubernetes API behaviour Kogg relies on](kubernetes-api-behaviour.md) - What building Kogg taught about the Kubernetes API that its documentation doesn't make obvious: CEL rules in a CRD schema, server-side apply with values Kubernetes stores in a form of its own, and how pods, containers and Deployments say why they don't run.
* [kro, and languages other than CUE](kro-and-configuration-languages.md) - What Kogg can borrow from kro, which composes resources through generated CRDs and CEL, and how Pkl, KCL and CEL compare with CUE for writing definitions.
