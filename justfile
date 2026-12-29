#!/usr/bin/env just --justfile
set default-script
# A recipe fails when any command of a pipe does, not only the last one
set script-interpreter := ['bash', '-euo', 'pipefail']
set lazy
set unstable

# Location to install dependencies to
bin_dir := justfile_directory() / "bin"

mod_version(mod) := shell("go list -m -f '{{if .Replace}}{{.Replace.Version}}{{else}}{{.Version}}{{end}}' $1", mod)
kube_api := "k8s.io/api"
kube_version(api_version) := replace_regex(api_version, "^v?[0-9]+\\.([0-9]+).*", "1.$1")
controller_gen := "sigs.k8s.io/controller-tools/cmd/controller-gen"
controller_gen_version := "v0.23.0"
envtest := "sigs.k8s.io/controller-runtime/tools/setup-envtest"
envtest_version := mod_version("sigs.k8s.io/controller-runtime")
use_envtest(print) := shell(f'{{ bin_dir }}/setup-envtest use {{ kube_version(mod_version(kube_api)) }} --bin-dir {{ bin_dir }} -p {{ print }}')
octocov := "github.com/k1LoW/octocov"
octocov_version := "v0.83.5"
gocloc := "github.com/hhatto/gocloc/cmd/gocloc"
gocloc_version := "v0.7.1"

# Where `just coverage` writes its profiles, which .octocov.yml reads
coverage_dir := bin_dir / "coverage"

# The Go files of the tests and of their helpers, as `just stats` counts them
test_files := '(_test\.go|^(test|internal/(apitest|mint|testenv))/.*\.go)$'

# The manifests to install, in the order they apply: the namespace first
install_manifests := "-f config/namespace.yaml -f config/crd -f config/rbac -f config/manager"

# The manager image of a release (ADR-0010)
release_image := "ghcr.io/testinfected/kogg"

# The cluster `just ci` creates and deletes, apart from the one you work with
# The CI clusters are named after this, and the version they test
ci_cluster := "kogg-ci"

import "just/kind.just"

# The images the acceptance tests run, pinned by digest, and loaded into Kind so its node never pulls them
test_images := "docker.io/library/nginx:1.27@sha256:fafd5f55296511cd0f1c991efa0cb85f323449bf643f3b6d760c6542f020d6e5 docker.io/curlimages/curl:8.24.0@sha256:dfbd2ed6ce77105eeb4d1311db1b852c8263bc77d14f69bc1324002f1bbfee3a"

# Create, delete and list the Kind clusters: just cluster <recipe>
mod cluster "just/cluster.just"

_:
    just --list --list-submodules

# Lint the knowledge bundle, the specs, the Go code, the GitHub workflows and the release
lint:
    okf validate knowledge --strict
    rumdl check knowledge specs examples README.md
    golangci-lint run --build-tags acceptance
    actionlint
    goreleaser check --quiet

# Build the manager binary into bin/
build: bin-dir
    go build -o {{ bin_dir }}/kogg ./cmd/kogg

# Generate the DeepCopy methods, the CRDs and the RBAC role from the code
generate: (install controller_gen controller_gen_version)
    {{ bin_dir }}/controller-gen object paths=./api/...
    {{ bin_dir }}/controller-gen crd paths=./api/... output:crd:artifacts:config=config/crd
    {{ bin_dir }}/controller-gen rbac:roleName=kogg-manager paths=./internal/... output:rbac:artifacts:config=config/rbac

# Run the unit and envtest tests, one sentence per test
test *args: envtest
    KUBEBUILDER_ASSETS={{ use_envtest("path") }} gotestsum --format testdox -- {{ args }} ./...

# Report how much of the production code the unit and envtest tests run, and the ratio of code to test: --html opens the code, covered lines in green
[arg("html", long="html", value="true")]
coverage html="false": envtest (install octocov octocov_version)
    mkdir -p {{ coverage_dir }}
    # Every production package, so that a test counts for each package it runs
    packages=$(go list ./cmd/... ./api/... ./internal/... | grep -vE '/internal/(apitest|mint|testenv)$' | paste -sd, -)
    KUBEBUILDER_ASSETS={{ use_envtest("path") }} gotestsum --format dots -- -coverpkg="${packages}" -coverprofile={{ coverage_dir }}/all.out ./...
    grep -v zz_generated {{ coverage_dir }}/all.out > {{ coverage_dir }}/cover.out
    {{ bin_dir }}/octocov
    if [ {{ html }} = true ]; then
        go tool cover -html={{ coverage_dir }}/cover.out
    fi

# Count the lines of production code, of test code and of acceptance specs, and of generated code apart
stats: (install gocloc gocloc_version)
    count() {
        {{ bin_dir }}/gocloc "$@" | awk '$1 == "TOTAL" { printf "%6d %7d %9d %7d\n", $2, $3, $4, $5 }'
    }
    printf '%-20s %6s %7s %9s %7s\n' "" Files Blank Comment Code
    printf '%-20s %s\n' "Production code" "$(count --fullpath --include-lang=Go --not-match='{{ test_files }}|zz_generated' cmd api internal test)"
    printf '%-20s %s\n' "Test code" "$(count --fullpath --include-lang=Go --match='{{ test_files }}' cmd api internal test)"
    printf '%-20s %s\n' "Acceptance specs" "$(count --include-lang=Gherkin specs)"
    printf '%-20s %s\n' "Generated code" "$(count --include-lang=Go --match='zz_generated' api)"

# Run the manager locally against the Kind cluster, with text logs: flags for the manager go after --
[arg("cluster", long="cluster")]
run cluster=kind_cluster *args:
    KUBECONFIG={{ kubeconfig(cluster) }} go run ./cmd/kogg --log-format=text {{ args }}

# Install a tool binary
install tool version: bin-dir
    cd {{ bin_dir }}
    bin=`basename {{ tool }}`
    target=${bin}-{{ version }}
    [ -f "${target}" ] && [ "$(readlink -- "${bin}" 2>/dev/null)" = "${target}" ] || {
        package={{ tool }}@{{ version }}
        echo "Downloading ${package}"
        target=${bin}-{{ version }}
        rm -f "${target}"
        GOBIN={{ bin_dir }} go install ${package}
        mv ${bin} ${target}
        ln -sf ${target} ${bin}
    }

bin-dir:
    mkdir -p {{ bin_dir }}

# Install setup-envtest and the API server and etcd binaries for envtest
envtest: (install envtest envtest_version)
    echo '{{ style("command", "Setting up envtest binaries...") }}'
    echo '{{ use_envtest("overview") }}'

# Build the manager image with ko, load it into the Kind cluster and deploy it
[arg("cluster", long="cluster")]
deploy cluster=kind_cluster:
    export KUBECONFIG={{ kubeconfig(cluster) }}
    # ko's kind.local and kind load docker-image look for Docker: build into Podman, then load an archive (ADR-0009)
    manifests=$(DOCKER_HOST=unix://${XDG_RUNTIME_DIR}/podman/podman.sock KO_DOCKER_REPO=ko.local ko resolve {{ install_manifests }})
    archive=$(mktemp --suffix=.tar)
    trap 'rm -f "${archive}"' EXIT
    for image in $(echo "${manifests}" | sed -n 's/^ *image: \(ko\.local\/.*\)$/\1/p' | sort -u); do
        rm -f "${archive}"
        podman save --quiet --format docker-archive -o "${archive}" "${image}"
        kind load image-archive --name {{ cluster }} "${archive}"
    done
    echo "${manifests}" | kubectl apply -f -
    kubectl -n kogg-system rollout status deployment/kogg-manager --timeout=120s

# Run the acceptance tests: the fixtures of the specs, with Godog, on the Kind cluster: flags for go test go after --
[arg("cluster", long="cluster")]
acceptance cluster=kind_cluster *args: (test-images cluster)
    KUBECONFIG={{ kubeconfig(cluster) }} gotestsum --format testdox -- -tags acceptance -count=1 {{ args }} ./test/acceptance

# Prepare a fresh CI runner to create Kind clusters on rootless Podman, as on a developer's machine
ci-runner:
    # Kind needs every cgroup controller delegated to the user, and a user systemd for its scope
    sudo mkdir -p /etc/systemd/system/user@.service.d
    printf '[Service]\nDelegate=yes\n' | sudo tee /etc/systemd/system/user@.service.d/delegate.conf >/dev/null
    sudo systemctl daemon-reload
    sudo loginctl enable-linger "$(id -un)"
    until [ -S "/run/user/$(id -u)/bus" ]; do sleep 1; done
    # Rootless Kind can't load the kernel modules of its network
    sudo modprobe -a ip_tables iptable_nat ip6_tables ip6table_nat nf_tables
    # Later steps reach the user's systemd and Podman socket, which ko builds into
    echo "XDG_RUNTIME_DIR=/run/user/$(id -u)" >> "${GITHUB_ENV:-/dev/null}"
    XDG_RUNTIME_DIR=/run/user/$(id -u) systemctl --user start podman.socket

# Release the version of the tag that CI runs on: the image, the install file and the GitHub release
release: only-on-a-tag-in-ci
    echo "${GITHUB_TOKEN}" | ko login ghcr.io --username "${GITHUB_ACTOR}" --password-stdin
    PUBLISH=true goreleaser release --clean

[private]
only-on-a-tag-in-ci:
    if [ "${GITHUB_ACTIONS:-}" != true ] || [ "${GITHUB_REF_TYPE:-}" != tag ]; then
        echo "Releases run from CI, when a version tag is pushed. To rehearse one: just release-snapshot" >&2
        exit 1
    fi

# Rehearse the release of the last commit, without publishing anything: the result is in bin/release-snapshot
release-snapshot tag="v0.0.0-snapshot":
    # goreleaser --snapshot writes no release notes: do a real release, in a clone with a tag of its own
    clone=$(mktemp -d)
    trap 'rm -rf "${clone}"' EXIT
    git clone --quiet {{ justfile_directory() }} "${clone}"
    cd "${clone}"
    git -c tag.gpgSign=false tag {{ tag }}
    MISE_TRUSTED_CONFIG_PATHS="${clone}" PUBLISH=false goreleaser release --clean --skip=publish,announce,sign
    rm -rf {{ bin_dir }}/release-snapshot
    mkdir -p {{ bin_dir }}/release-snapshot
    cp bin/install.yaml bin/release/checksums.txt bin/release/CHANGELOG.md {{ bin_dir }}/release-snapshot

# Build the image of a release and write bin/install.yaml, which names it by digest: push says whether to publish and sign the image
[private]
install-file tag push: bin-dir
    KO_DOCKER_REPO={{ release_image }} ko resolve {{ install_manifests }} --bare --platform=linux/amd64,linux/arm64 --tags {{ tag }} --push={{ push }} > {{ bin_dir }}/install.yaml
    if [ {{ push }} = true ]; then
        cosign sign --yes "$(sed -n 's|^ *image: \({{ release_image }}[:@].*\)$|\1|p' {{ bin_dir }}/install.yaml)"
    fi

# Run every check a change must pass, the acceptance tests on fresh clusters of their own, with the oldest and newest supported Kubernetes
ci: lint test ci-acceptance

# Run the acceptance tests with the oldest and the newest supported Kubernetes, at the same time
[parallel]
[private]
ci-acceptance: (ci-acceptance-on "oldest" oldest_node_image) (ci-acceptance-on "newest" newest_node_image)

# Run the acceptance tests on a fresh cluster of their own, from a node image, each line of output labelled with the version
[private]
ci-acceptance-on version image:
    cluster={{ ci_cluster }}-{{ version }}
    {
        just cluster delete --cluster "${cluster}"
        just cluster create --cluster "${cluster}" --image {{ image }}
        just deploy --cluster "${cluster}"
        just acceptance --cluster "${cluster}"
        just cluster delete --cluster "${cluster}"
    } 2>&1 | sed -u 's/^/[{{ version }}] /'

# Load the images the acceptance tests run into the Kind cluster, unless its node has them
[arg("cluster", long="cluster")]
test-images cluster=kind_cluster:
    archive=$(mktemp --suffix=.tar)
    trap 'rm -f "${archive}"' EXIT
    for pinned in {{ test_images }}; do
        image=${pinned%@*}
        ! podman exec {{ cluster }}-control-plane crictl inspecti "${image}" >/dev/null 2>&1 || continue
        podman pull --quiet "${pinned}" >/dev/null
        podman tag "${pinned}" "${image}"
        rm -f "${archive}"
        podman save --quiet --format docker-archive -o "${archive}" "${image}"
        kind load image-archive --name {{ cluster }} "${archive}"
    done
