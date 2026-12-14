# Static, self-hosted build of https://github.com/Fechin/ssh-key-generator

ARG NODE_IMAGE=node:24-alpine
ARG SWS_IMAGE=ghcr.io/static-web-server/static-web-server:2.44.3

# ---- build ---------------------------------------------------------------
FROM ${NODE_IMAGE} AS build
ARG APP_REF=c182edee2a4b83278d82c3aad44dc2c987e57e16
# URL path the app is served under: "/" or e.g. "/ssh/" (both slashes required)
ARG BASE_PATH=/
ENV BASE_PATH=${BASE_PATH}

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

# ---- runtime: scratch image, one static binary, no shell -----------------
FROM ${SWS_IMAGE}
ARG BASE_PATH=/
COPY --from=build /tmp/sws.toml /etc/sws.toml
# Files live under the base path, so a proxy forwards the URI unchanged
COPY --from=build /src/dist /srv/www${BASE_PATH}
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/static-web-server", "--config-file", "/etc/sws.toml"]