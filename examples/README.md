# Examples

Applications to try, one situation at a time. They run on `v0.2.0-alpha.2`,
[installed](../README.md#install) on a cluster, or on the latest code
[deployed on Kind](../README.md#try-the-latest-code).

Then, from the root of the repository, with the first line on Kind only:

```sh
export KUBECONFIG=$(just cluster kubeconfig)
kubectl create namespace demo
alias kd='kubectl -n demo'
```

## Two components that reach each other

```sh
kd apply -f examples/1-shop.yaml
kd get applications,deployments,services
kd exec deploy/web -- curl -s http://api
```

`web` gets the nginx welcome page from `api`, by its name.

## Command, arguments and variables

```sh
kd apply -f examples/2-greeter.yaml
kd get application greeter -o jsonpath='{range .status.components[*]}{.name}: {.message}{"\n"}{end}'
```

The pod can't start: it takes variables from a ConfigMap and a Secret that
don't exist yet. After a few seconds, the component says which one it misses
first, without reading its pods:

```text
greeter: 0 of 1 replicas ready: ConfigMap "greeter" not found
```

Create them, and it starts by itself after a few seconds, its message gone:

```sh
kd apply -f examples/2-greeter-settings.yaml
kd exec deploy/greeter -- curl -s localhost
```

## Readiness probe

```sh
kd apply -f examples/3-catalog.yaml
kd get application catalog -w
```

The Application is ready after about 20 seconds, once its page `/ready` exists.
Then apply a change whose probe requests a page that never exists:

```sh
kd apply -f examples/3-catalog-broken.yaml
kd describe application catalog
kd exec deploy/catalog -- curl -s http://catalog/ready
```

The status says that one old replica is left, and that replica still answers.
Apply `3-catalog.yaml` again to repair it.

## Liveness probe

```sh
kd apply -f examples/4-search.yaml
kd get pods -l kogg.io/component=search -w
```

The component hangs after 30 seconds: its page `/alive` goes away. A few
seconds later, its probe has failed 3 times, and Kubernetes restarts the
container: `RESTARTS` goes up, and the pod keeps its name. The component works
again, until it hangs again. After a few restarts, Kubernetes waits longer
before each new one, and shows `CrashLoopBackOff` meanwhile.

## CPU and memory

```sh
kd apply -f examples/5-thumbnails.yaml
kd describe pods -l kogg.io/component=thumbnails
```

The container requests `100m` of CPU and `32Mi` of memory, and is limited to
`500m` and `64Mi`: the limit of `"0.5"` CPU reads as `500m`. Ten seconds after
it starts, it reads 100 MB into memory, more than its limit:

```sh
kd get pods -l kogg.io/component=thumbnails -w
```

Kubernetes stops the container and starts it again: `RESTARTS` goes up, and
`STATUS` shows `OOMKilled` until the next start. As with the liveness probe,
Kubernetes waits longer before each new restart.

The component says why, without reading its pods:

```sh
kd get application thumbnails \
  -o jsonpath='{range .status.components[*]}{.name}: {.message}{"\n"}{end}'
```

Its message is `0 of 1 replicas ready: the container goes over its memory
limit, and is restarted`. During the ten seconds the container runs after
each restart, the component is ready and its message is empty: nothing is
wrong yet.

## A Deployment that isn't Kogg's

```sh
kd apply -f examples/6-billing.yaml
kd describe application billing
```

The Application is stalled, as someone else created a Deployment with the name
of its component. Delete that one, and Kogg creates its own:

```sh
kd delete deployment billing
```

## Mistakes

```sh
kd apply -f examples/7-invalid.yaml
```

Four mistakes are reported at once, and nothing is created.

## Clean up

```sh
kubectl delete namespace demo
```
