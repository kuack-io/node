# Kuack Node

Go 1.25 Virtual Kubelet provider that registers a virtual Kubernetes node, accepts WebSocket connections from browser agents, schedules WASM pods onto them, and streams logs back to Kubernetes.

## Architecture and Key Paths

- `main.go`, `pkg/app/` - Application entrypoint, lifecycle wiring, and controller setup.
- `pkg/config/` - Env-var configuration (`NODE_NAME`, `HTTP_LISTEN_ADDR`, `KUBECONFIG`, `KLOG_VERBOSITY`, ports, agent auth token).
- `pkg/provider/` - Virtual Kubelet provider implementation, resource aggregation, and agent management.
- `pkg/http/` - Public server (`:8080`) serving agent WebSocket `/` and embedded registry proxy `/registry`; internal kubelet server (`:10250`) serving `/containerLogs/` and `/healthz`.
- `pkg/k8s/`, `pkg/tls/`, `pkg/health/`, `pkg/server/` - Kubernetes client helpers, TLS setup, health endpoint, and base HTTP server.
- `pkg/registry/` - Embedded OCI-to-WASM registry proxy (currently active). Standalone extraction lives in `../registry` and is not yet wired into `node` or `helm`.
- `pkg/testutil/` - Shared test helpers (excluded from `make test` coverage).

## Contracts and Constraints

- WebSocket protocol (`pkg/http/agent_server.go`) uses JSON envelopes `{type, timestamp, data}` with message types `register`, `heartbeat`, `pod_spec`, `pod_status`, `pod_delete`, and `pod_logs`. Duplicate `browserId` connections close with code `4001`; heartbeat check interval is `30s` (`readTimeout = 60s`). Changes here must stay in sync with `../agent` and `../e2e`.
- Scheduling contract: node label `kuack.io/node-type: kuack-node`, taint `kuack.io/provider=kuack:NoSchedule`.
- WASI `IOV_MAX = 1024`: `browser_wasi_shim` rejects more than 1024 iovecs, so the provider strips auto-injected Kubernetes service discovery env vars.
- K3s limitation: `kubectl logs` fails on K3s due to its remotedialer kubelet tunnel; test log streaming on Minikube, Kind, EKS, or GKE.
- Single-node topology today: state is in memory with no horizontal coordination yet.
- Config, port, flag, or env-var changes affect `../helm` and `../devspace`.

## Development and Verification

- `make check` - Runs `fmt`, `vet`, `lint` (`golangci-lint`), `sec` (`gosec`), and `test`.
- `make build` - Builds static Linux `amd64` binary `kuack-node`.
- `make test` - Runs `go test -coverprofile=coverage.out` (excluding `pkg/testutil`).
- Commits follow Conventional Commits (`commitlint` and `gitleaks` via `.pre-commit-config.yaml`).

## Kuack Ecosystem

| Repo | Role | Local Hint |
| --- | --- | --- |
| [kuack](https://github.com/kuack-io/kuack) | Umbrella home repo and quickstart | `../kuack` |
| [node](https://github.com/kuack-io/node) | Virtual Kubelet provider (Go, this repo) | `.` |
| [agent](https://github.com/kuack-io/agent) | Browser agent library and demo UI (TypeScript) | `../agent` |
| [registry](https://github.com/kuack-io/registry) | Standalone OCI-to-WASM registry gateway (Go, Redis) | `../registry` |
| [helm](https://github.com/kuack-io/helm) | Helm chart deploying `kuack-node` and `kuack-agent` | `../helm` |
| [checker](https://github.com/kuack-io/checker) | Dual-target example WASM workload (Rust) | `../checker` |
| [c2w-examples](https://github.com/kuack-io/c2w-examples) | Multi-arch `container2wasm` example images | `../c2w-examples` |
| [devspace](https://github.com/kuack-io/devspace) | Local DevSpace + Minikube dev environment | `../devspace` |
| [e2e](https://github.com/kuack-io/e2e) | Playwright + Cucumber BDD e2e test suite | `../e2e` |
| [docs](https://github.com/kuack-io/docs) | Docs-as-code source of truth (`public/`) | `../docs` |
| [.github](https://github.com/kuack-io/.github) | GitHub organization profile (`profile/README.md`) | `../.github` |
