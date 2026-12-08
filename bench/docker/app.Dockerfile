# Every setup runs in this image: the Laravel binaries, their .env files and all the Nuxt builds.
FROM node:26-slim
WORKDIR /bench
COPY go/bench-linux go/.env go/
COPY rust/bench-linux rust/.env rust/
COPY nuxt/.output nuxt/.output
COPY nuxt/.output-spa nuxt/.output-spa
COPY nuxt/.output-ssr nuxt/.output-ssr
COPY nuxt/.output-spa-cluster nuxt/.output-spa-cluster
COPY nuxt/.output-ssr-cluster nuxt/.output-ssr-cluster
