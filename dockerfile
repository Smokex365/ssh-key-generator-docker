# syntax=docker/dockerfile:1.7
# Static, self-hosted build of https://github.com/Fechin/ssh-key-generator

ARG NODE_IMAGE=node:24-alpine
ARG SWS_IMAGE=ghcr.io/static-web-server/static-web-server:2.44.3

# ---- build ---------------------------------------------------------------
FROM ${NODE_IMAGE} AS build
ARG APP_REF=c182edee2a4b83278d82c3aad44dc2c987e57e16

# Source pinned to a full commit SHA (no git needed)
ADD https://github.com/Fechin/ssh-key-generator.git#${APP_REF} /src
# ssh-keygen is used by the crypto interoperability tests (build stage only)
RUN apk add --no-cache openssh-keygen \
 && chown -R node:node /src \
 && npm install -g pnpm@10.34.9
WORKDIR /src
USER node

# Exact lockfile versions; dependency install scripts stay blocked (pnpm 10 default)
RUN pnpm install --frozen-lockfile

# Remove Google Analytics and ad loaders; fail if upstream changed their shape
RUN node <<'JS'
const fs = require('fs')
let html = fs.readFileSync('index.html', 'utf8')
for (const marker of ['<!-- Google Analytics', '<!-- Ad.Plus']) {
  const re = new RegExp(marker + '[\\s\\S]*?</script>')
  if (!re.test(html)) throw new Error('not found: ' + marker)
  html = html.replace(re, '')
}
if (/googletagmanager|doubleclick|googletag/.test(html)) throw new Error('tracker left in index.html')
fs.writeFileSync('index.html', html)
JS

RUN pnpm test:crypto && pnpm build && rm -f dist/_headers dist/_routes.json dist/ads.txt

# Server config, with a CSP hash for each remaining inline script
RUN node <<'JS'
const fs = require('fs')
const crypto = require('crypto')
const html = fs.readFileSync('dist/index.html', 'utf8')
const hashes = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)]
  .map(m => `'sha256-${crypto.createHash('sha256').update(m[1]).digest('base64')}'`)
const csp = [
  "default-src 'none'",
  `script-src 'self' ${hashes.join(' ')}`,
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data:",
  "font-src 'self'",
  "connect-src 'self'",
  "worker-src 'self'",
  "manifest-src 'self'",
  "base-uri 'none'",
  "form-action 'none'",
  "frame-ancestors 'none'",
].join('; ')
fs.writeFileSync('/tmp/sws.toml', `[general]
host = "0.0.0.0"
port = 8080
root = "/srv/www"
page404 = "/srv/www/404.html"
log-level = "warn"
directory-listing = false
disable-symlinks = true
security-headers = false
cache-control-headers = false
compression = true

[advanced]

[[advanced.headers]]
source = "**/*"
[advanced.headers.headers]
Content-Security-Policy = "${csp}"
X-Content-Type-Options = "nosniff"
X-Frame-Options = "DENY"
Referrer-Policy = "no-referrer"
Permissions-Policy = "camera=(), geolocation=(), microphone=(), payment=(), usb=()"
Cross-Origin-Opener-Policy = "same-origin"
Cross-Origin-Resource-Policy = "same-origin"
Cache-Control = "no-cache"
`)
JS

# ---- runtime: scratch image, one static binary, no shell -----------------
FROM ${SWS_IMAGE}
COPY --from=build /tmp/sws.toml /etc/sws.toml
COPY --from=build /src/dist /srv/www
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/static-web-server", "--config-file", "/etc/sws.toml"]