---
type: Fact
title: Glossary
description: "The ubiquitous language of Kogg: each domain term, its meaning, and its name in the code."
tags: [domain, glossary, ubiquitous-language]
generated: { by: agent/mcp, at: "2027-01-02T02:36:33Z" }
status: draft
---

The ubiquitous language of Kogg. A term enters the glossary before it
enters the code, and code uses the term exactly as written here.

| Term | Meaning | In the code |
| --- | --- | --- |
| *Application* | The OAM resource a user writes to describe what to run: its components, traits and policies. | `v1alpha1.Application`, in `api/v1alpha1` |
| *Platform developer* | A user who builds the platform on Kubernetes: decides which kinds of components, traits and policies are available, and how each runs on the cluster. | — |
| *Application developer* | The end user: deploys their applications on Kubernetes by writing Applications from what the platform offers. | — |
| *Reconciliation* | One pass of the controller that brings the cluster towards the state an Application describes. | `Reconcile` of `application.Reconciler`, in `internal/application` |
| *Component* | One part of an Application that runs on the cluster, such as a service or a worker. It names a component type and gives the values of its parameters. | `v1alpha1.Component`, in `spec.components` of the Application |
| *Component type* | What a component is an instance of: its parameters, and the resources it creates on the cluster. Named by the component in its `type` field. | `v1alpha1.ComponentType`, the `type` field of a component; `component.Type`, in `internal/component`, renders and reports a type (spec `0005`) |
| *Properties* | The values a component gives to the parameters of its component type, such as `image: nginx:1.27`. The component type declares the parameters; the component gives the properties. | `properties`; `v1alpha1.Properties`, shared by the built-in types |
| *stateless* | The built-in component type for a long-running container whose replicas are interchangeable. It creates a Deployment, and a Kubernetes Service when ports are given. A component with ports is a server; one without is a worker. | `v1alpha1.ComponentTypeStateless`, rendered by `internal/component/stateless`; `stateless.Exposed` tells a server |
| *stateful* | The built-in component type for a long-running container whose replicas each keep a name, such as `db-0`, and volumes of their own, such as a database. It creates a StatefulSet, and a Kubernetes Service without an address of its own that gives the replicas their names. It takes the properties of `stateless`, and volumes. | `v1alpha1.ComponentTypeStateful`, rendered by `internal/component/stateful` (spec `0005`) |
| *Volume* | Storage that a `stateful` component declares by name, with the path where its container sees it, a size and a storage class. Each replica has its own for each volume, which outlives the pod, the component and the Application: Kogg never deletes it. | `v1alpha1.Volume`, in the `volumes` property; a volume claim template of the StatefulSet (spec `0005`) |
| *Foreign resource* | A resource with the name a component would use, that its Application doesn't control: created by someone else, or by another Application. Kogg leaves it unchanged and records a `ResourceConflict` event. It is reported as a conflict of the component. | `isForeign` and `conflict`, in `internal/application`; `v1alpha1.ResourceConflictReason` |
| *Leftover* | A resource that an Application controls and none of its components needs any more, such as the Deployment of a removed component. Kogg removes it once every component is applied. | `isLeftover` and `removeLeftovers`, in `internal/application` |
| *Ready* | Whether something runs what was last applied. A component is ready when every desired replica of its workload is updated and available, or only ready for a *stateful* one, zero replicas included; an Application is ready when all its components are, and no leftover failed to be removed. Reported by the `Ready` condition of the Application. | `v1alpha1.ReadyCondition`; the `ready` field of `v1alpha1.ComponentStatus`, from the health `inspect.Deployment` or `inspect.StatefulSet` gives |
| *Reconciling* | Whether an Application is still moving towards its latest change: until Kogg has applied it and every replica of each component runs it, available or not, and while a leftover can't be removed. Reported by the `Reconciling` condition, which tools built on `kstatus` read as work in progress. | `v1alpha1.ReconcilingCondition`, from the `reconciliation` type of `internal/application` |
| *Stalled* | Whether an Application can't become ready until someone acts, such as when a foreign resource is in the way. A component that is still starting, or whose pods fail, doesn't stall it, as it may recover by itself. Reported by the `Stalled` condition, which tools built on `kstatus` read as a failure. | `v1alpha1.StalledCondition` |
| *Cause* | Why a component that isn't ready doesn't run, found in the pods of its latest change, such as a missing Secret or an image that can't be pulled. It ends the message of the component, in Kogg's words. A component gives one cause at most. | `cause`, in `internal/inspect` (spec `0007`) |
| *Inspection* | What Kogg makes of one Kubernetes resource and the objects it depends on: its health and its observations. Each kind of resource has its own, judged from plain Kubernetes objects, and a component type picks from the inspections of its resources what its status says (ADR-0021). | `internal/inspect`, one function per kind (spec `0007`) |
| *Health* | Whether a Kubernetes resource is ready, and if not, a message for people that says why, ending with a cause when there is one. Part of its inspection. | In `internal/inspect` (spec `0007`) |
| *Observations* | Short, named facts about what runs, for people to read, such as the replicas of a Deployment or the address of a Service. A component reports those its component type picks from the inspections of its resources. Tools rely on conditions instead. | The `observations` field of `v1alpha1.ComponentStatus`; `Observations` of `inspect.Inspection`, gathered by `inspect.Merge` |

**Draft.** OAM terms such as *trait*, *policy* and
*workflow* are added when a spec first needs them, with the
meaning Kogg gives them. Their scope is an
[open question](../project/open-questions.md).
