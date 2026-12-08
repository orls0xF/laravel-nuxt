# Builds every setup of the benchmark from this repository's code. The build context is the
# repository root: docker build -f bench/Dockerfile --target app .

# The Nuxt app, built once for laravel-nuxt and four times for Nuxt (Nitro)
FROM node:26-slim AS nuxt
RUN npm install -g pnpm@12.26.0
WORKDIR /src
COPY . .
RUN pnpm install --frozen-lockfile
WORKDIR /src/bench/nuxt
RUN for build in laravel nitro-spa nitro-ssr nitro-spa-cluster nitro-ssr-cluster; do pnpm run build:$build; done

FROM golang:1.27-bookworm AS go
WORKDIR /src
COPY go go
COPY bench/go bench/go
RUN cd bench/go && CGO_ENABLED=0 go build -o /out/server .

FROM rust:1-slim-bookworm AS rust
WORKDIR /src
COPY rust rust
COPY bench/rust bench/rust
RUN cd bench/rust && cargo build --release && cp target/release/laravel-nuxt-bench /out-server

# Every setup runs in this image
FROM node:26-slim AS app
WORKDIR /bench
COPY --from=nuxt /src/bench/nuxt/.output nuxt/.output
COPY --from=nuxt /src/bench/nuxt/.output-spa nuxt/.output-spa
COPY --from=nuxt /src/bench/nuxt/.output-ssr nuxt/.output-ssr
COPY --from=nuxt /src/bench/nuxt/.output-spa-cluster nuxt/.output-spa-cluster
COPY --from=nuxt /src/bench/nuxt/.output-ssr-cluster nuxt/.output-ssr-cluster
COPY --from=go /out/server go/server
COPY --from=rust /out-server rust/server
COPY bench/go/.env.example go/.env
COPY bench/rust/.env.example rust/.env
RUN cd go && ./server key:generate && cd ../rust && ./server key:generate

# The load generator: oha, and measure.py to read the server's CPU and memory from /proc
FROM python:3-slim AS runner
ARG TARGETARCH
ADD --chmod=755 https://github.com/hatoo/oha/releases/download/v1.17.0/oha-linux-${TARGETARCH} /usr/local/bin/oha
COPY bench/measure.py /measure.py
