# Static, self-hosted build of https://github.com/Fechin/ssh-key-generator

ARG NODE_IMAGE=node:24-alpine
ARG GO_IMAGE=golang:1.27-alpine

# ---- build ---------------------------------------------------------------
FROM ${NODE_IMAGE} AS build
ARG APP_REF=c182edee2a4b83278d82c3aad44dc2c987e57e16
# Placeholder: the server swaps in the real BASE_PATH when the container starts
ENV BASE_PATH=/__BASE_PATH__/

# Source pinned to a full commit SHA (no git needed)
ADD https://github.com/Fechin/ssh-key-generator.git#${APP_REF} /src
# ssh-keygen is used by the crypto interoperability tests (build stage only)
RUN apk add --no-cache openssh-keygen \
 && chown -R node:node /src \
 && npm install -g pnpm@10.34.9
COPY build/ /opt/build/
WORKDIR /src
USER node

# Exact lockfile versions; dependency install scripts stay blocked (pnpm 10 default)
RUN pnpm install --frozen-lockfile

# Strip trackers and add base path support, then test, build and verify
RUN node /opt/build/patch.mjs \
 && pnpm test:crypto \
 && pnpm build \
 && rm -f dist/_headers dist/_routes.json dist/ads.txt \
 && node /opt/build/config.mjs

# ---- web server ----------------------------------------------------------
FROM ${GO_IMAGE} AS server
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY server/ /server-src/
WORKDIR /server-src
RUN go vet ./... \
 && go test ./... \
 && go build -trimpath -ldflags="-s -w" -o /out/server .

# ---- runtime: one static binary and the site, no shell --------------------
FROM scratch
COPY --from=server /out/server /server
COPY --from=build /src/dist /site
# "/" or a subfolder such as "/ssh/"; override with: docker run -e BASE_PATH=...
ENV BASE_PATH=/ GOMEMLIMIT=48MiB
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/server"]
