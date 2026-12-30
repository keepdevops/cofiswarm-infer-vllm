# Multi-stage image for the cofiswarm-infer-vllm Go sidecar.
# Does not install or run vLLM; point COFISWARM_VLLM_SERVER_URL at a separate engine.

FROM golang:1.25-bookworm AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
	-o /out/cofiswarm-infer-vllm ./cmd/cofiswarm-infer-vllm

FROM debian:bookworm-slim

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl \
	&& rm -rf /var/lib/apt/lists/* \
	&& useradd --system --uid 1000 --create-home --home-dir /home/sidecar \
		--shell /usr/sbin/nologin sidecar

COPY --from=build /out/cofiswarm-infer-vllm /usr/local/bin/cofiswarm-infer-vllm

USER sidecar
WORKDIR /home/sidecar

# Required in HTTP mode (no baked-in default in the binary).
ENV COFISWARM_INFER_LISTEN=:9089
EXPOSE 9089

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
	CMD curl -fsS http://127.0.0.1:9089/healthz || exit 1

ENTRYPOINT ["cofiswarm-infer-vllm"]
