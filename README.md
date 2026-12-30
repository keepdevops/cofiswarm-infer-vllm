# cofiswarm-infer-vllm

Go sidecar that reports whether a local [vLLM](https://github.com/vllm-project/vllm) OpenAI-compatible server is reachable, over HTTP or the Cofiswarm NATS observer bus.

## What it does

`cofiswarm-infer-vllm` does **not** run vLLM or proxy chat/completions traffic. It fronts an already-running vLLM (or compatible) server and exposes:

| Mode | Surface | Behavior |
|------|---------|----------|
| HTTP (default) | `GET /healthz` | Process liveness: always returns `ok` while this process is up |
| HTTP | `GET /v1/info` | JSON: engine name, configured server URL, and `available` from `GET {server}/v1/models` |
| Bus (`-bus`) | NATS subjects `swarm.observer.infer.vllm.health` / `.info` | Same contract as the HTTP endpoints, plus component announce/goodbye via `cofiswarm-observer-sdk` |

Engine reachability (`internal/engine`):

1. Base URL = `COFISWARM_VLLM_SERVER_URL`, or else `http://127.0.0.1:$COFISWARM_INFER_PORT` (default port `8000`).
2. Probe = `GET {url}/v1/models` with a 3s timeout; 2xx means available.

In HTTP mode, optional carrier presence (`COFISWARM_BRIDGE_URL`) can register this process in the observer live roster without NATS; unset means a no-op.

## Part of Cofiswarm

This repository is a self-supporting Go module of the larger Cofiswarm application: the `infer-vllm` role that tells the swarm whether a vLLM engine server is up.

**Part of [Cofiswarm](https://keepdevops.github.io/cofiswarm-desktop/)** · Author: Bret Kuhne, Coficube LLC

## Requirements

- Go **1.25** (see `go.mod`)
- Network access to resolve `github.com/keepdevops/cofiswarm-observer-sdk` (and its NATS deps) on first build
- For `-bus` mode: a reachable NATS server (default `nats://127.0.0.1:4222`)
- A separate vLLM (or OpenAI-compatible) process if you want `/v1/info` / `.info` to report `available: true`

## Install / build

```bash
git clone https://github.com/keepdevops/cofiswarm-infer-vllm.git
cd cofiswarm-infer-vllm
make build
# equivalent: go build -o bin/cofiswarm-infer-vllm ./cmd/cofiswarm-infer-vllm
```

Binary: `bin/cofiswarm-infer-vllm`

### Docker

`deploy/Dockerfile` builds this Go sidecar only (not vLLM). Multi-stage: compile in `golang:1.25-bookworm`, run as uid `1000` on `debian:bookworm-slim` with default `COFISWARM_INFER_LISTEN=:9089`.

```bash
docker build -f deploy/Dockerfile -t cofiswarm-infer-vllm .
docker run --rm -p 9089:9089 cofiswarm-infer-vllm
curl -sS http://127.0.0.1:9089/healthz   # -> ok
```

Override listen or engine target with `-e` / flags as needed (`COFISWARM_VLLM_SERVER_URL`, `-listen`, etc.). The image `HEALTHCHECK` probes `GET /healthz` on port `9089`.

## Usage

Flags (`./bin/cofiswarm-infer-vllm -h`):

| Flag | Default | Meaning |
|------|---------|---------|
| `-listen` | `$COFISWARM_INFER_LISTEN` | HTTP listen address (required in HTTP mode; no baked-in port) |
| `-bus` | off | Serve on NATS instead of HTTP |
| `-nats` | `nats://127.0.0.1:4222` | NATS URL for bus mode |

### HTTP metadata (verified)

Without `-listen` / `COFISWARM_INFER_LISTEN`, the process exits:

```text
infer-vllm: set -listen or COFISWARM_INFER_LISTEN
```

Start and probe:

```bash
./bin/cofiswarm-infer-vllm -listen :19089
curl -sS http://127.0.0.1:19089/healthz          # -> ok
curl -sS http://127.0.0.1:19089/v1/info
# with no engine on :8000, available is false and error explains the dial failure
```

Point at a live OpenAI-compatible `/v1/models` endpoint:

```bash
COFISWARM_VLLM_SERVER_URL=http://127.0.0.1:18000 ./bin/cofiswarm-infer-vllm -listen :19089
curl -sS http://127.0.0.1:19089/v1/info
# -> {"schema_version":"1.0.0","ok":true,"engine":"vllm","server":"http://127.0.0.1:18000","available":true}
```

Stop with SIGINT/SIGTERM (HTTP mode shuts down the server and stops presence).

### Bus mode

```bash
./bin/cofiswarm-infer-vllm -bus
# without NATS: bus connect nats://127.0.0.1:4222: nats: no servers available for connection
./bin/cofiswarm-infer-vllm -bus -nats nats://127.0.0.1:4222
```

### Tests

```bash
make test          # builds binary + ./test/scripts/assert-layout.sh infer-vllm
go test ./...      # unit tests under internal/bus (engine availability + health contract)
```

`make test` does **not** run `go test`; run that separately.

## Configuration

| Variable | Used by | Role |
|----------|---------|------|
| `COFISWARM_INFER_LISTEN` | `main` | Default for `-listen` |
| `COFISWARM_VLLM_SERVER_URL` | `internal/engine` | Full base URL of the engine (wins over port) |
| `COFISWARM_INFER_PORT` | `internal/engine` | Port when URL unset (default `8000` → `http://127.0.0.1:8000`) |
| `COFISWARM_BRIDGE_URL` | HTTP mode presence | Optional zmq-bridge base for observer roster; empty = no-op |

`configs/infer-vllm.env.example` sets `COFISWARM_INFER_LISTEN` and `COFISWARM_INFER_PORT` (engine port when `COFISWARM_VLLM_SERVER_URL` is unset).

The process does not load XDG config/state paths itself. `test/standalone/` is an XDG-shaped sandbox used only by layout tests (`test/scripts/env.sh`, `assert-layout.sh`).

## Status / limitations

- **Sidecar only**: no inference API, no request proxying, no model loading. The Docker image likewise does **not** bundle vLLM.
- **HTTP `/healthz` is process-only**; engine down still returns `ok`. Engine state belongs in `/v1/info` / `.info` (`available` + `error`). The container `HEALTHCHECK` matches that process-liveness contract.
- **Bus mode** needs a live NATS broker; announce subjects are provided by `cofiswarm-observer-sdk`, not redefined here. The default container entrypoint is HTTP mode.
- **`legacy/cpp/`** holds older C++ model-path validators (`validate_vllm_model`, `validate_docker_vllm_model`). Nothing in the Makefile or Go code builds or calls them.
- No GitHub Actions / CI config in-repo.

## License

Apache License 2.0. See [LICENSE](LICENSE).

Copyright 2026 Bret Kuhne, Coficube LLC
