# ssh-key-generator-docker

A hardened, self-hosted Docker build of [Fechin/ssh-key-generator](https://github.com/Fechin/ssh-key-generator), a free, open-source SSH key generator that runs entirely in your browser. Generate Ed25519 or RSA keys. Your private keys never leave your device.

![SSH Key Generator](https://raw.githubusercontent.com/Fechin/ssh-key-generator/c182edee2a4b83278d82c3aad44dc2c987e57e16/public/og.webp)

## How this differs from upstream

- **No analytics or ads.** Google Analytics and the ad loaders are removed at build time.
- **Minimal runtime.** A `scratch` image holding only [Static Web Server](https://static-web-server.net) and the site. No shell or package manager.
- **Non-root,** and works with a read-only filesystem and all capabilities dropped.
- **Strict Content Security Policy.** Scripts and connections are limited to your own host.
- **Pinned source.** Upstream is fetched at a specific commit, and dependencies come from its lockfile.
- **Subdomain or subfolder.** The URL path is configurable at build time.

## Features

- **Ed25519** (recommended) and **RSA** (2048/4096-bit) key generation
- OpenSSH output format, SHA256 fingerprints and optional passphrase encryption
- `ssh-keygen` command generator for macOS, Linux and Windows
- Visual `~/.ssh/config` builder, including ProxyJump and agent forwarding
- Setup guides for GitHub, GitLab, Bitbucket, AWS EC2, Azure and DigitalOcean
- Installable Progressive Web App that works offline
- 30 interface languages

## Repository layout

```
.
├── Dockerfile                    # Two-stage build
├── build/
│   ├── patch.mjs                 # Removes trackers, adds base path support
│   └── config.mjs                # Checks links, writes the web server config
└── .github/workflows/docker.yml  # Build, test and push
```

## Quick start

```bash
git clone https://github.com/Smokex365/ssh-key-generator-docker.git
cd ssh-key-generator-docker
docker build -t ssh-keygen-web .

docker run --rm \
  --read-only --cap-drop ALL --security-opt no-new-privileges \
  -p 127.0.0.1:8080:8080 ssh-keygen-web
```

Open <http://localhost:8080>.

> **HTTPS is required anywhere other than `localhost`.** Browsers only provide the Web Crypto API in secure contexts, so put a TLS reverse proxy in front.

## Build arguments

| Argument | Default | Purpose |
|---|---|---|
| `BASE_PATH` | `/` | URL path the app is served under. Needs a leading and trailing slash, such as `/ssh/`. |
| `APP_REF` | Pinned in `Dockerfile` | Full commit SHA of the upstream app. |
| `NODE_IMAGE` | `node:24-alpine` | Build stage image. |
| `SWS_IMAGE` | `ghcr.io/static-web-server/static-web-server:2.44.3` | Runtime server image. |

## Deployment

The examples use [SWAG](https://docs.linuxserver.io/general/swag/), with the app on a Docker network shared with the proxy. No port needs to be published.

| | Subdomain | Subfolder |
|---|---|---|
| Example URL | `https://ssh.example.com/` | `https://example.com/ssh/` |
| `BASE_PATH` | `/` | `/ssh/` |
| Browser isolation | Own origin | Shares an origin with other apps on the host |

A **subdomain is recommended** for a key generator. In a subfolder, a compromised app on the same hostname could tamper with this one.

### Docker Compose

Save as `compose.yaml` in the repository root:

```yaml
services:
  ssh-keygen-web:
    build:
      context: .
      args:
        BASE_PATH: ${BASE_PATH:-/}
    image: ssh-keygen-web
    container_name: ssh-keygen-web
    restart: unless-stopped
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    pids_limit: 64
    mem_limit: 64m
    networks: [proxy]

networks:
  proxy:
    external: true
    name: swag_default # your proxy's network; see `docker network ls`
```

### Option A: subdomain

1. Build and start the app:

   ```bash
   docker compose up -d --build
   ```

2. Make sure DNS and your SWAG certificate cover the subdomain (the `SUBDOMAINS` setting, or a wildcard).

3. Save as `/config/nginx/proxy-confs/ssh.subdomain.conf` in SWAG:

   ```nginx
   server {
       listen 443 ssl;
       listen [::]:443 ssl;

       server_name ssh.*;

       include /config/nginx/ssl.conf;

       location / {
           include /config/nginx/resolver.conf;
           set $upstream_app ssh-keygen-web;
           set $upstream_port 8080;
           set $upstream_proto http;
           proxy_pass $upstream_proto://$upstream_app:$upstream_port;
       }
   }
   ```

4. Restart SWAG.

### Option B: subfolder

1. Build and start the app with the path:

   ```bash
   BASE_PATH=/ssh/ docker compose up -d --build
   ```

   To keep the setting, put `BASE_PATH=/ssh/` in a `.env` file beside `compose.yaml`.

2. Save as `/config/nginx/proxy-confs/ssh.subfolder.conf` in SWAG:

   ```nginx
   location = /ssh {
       return 301 /ssh/;
   }

   location ^~ /ssh/ {
       include /config/nginx/resolver.conf;
       set $upstream_app ssh-keygen-web;
       set $upstream_port 8080;
       set $upstream_proto http;
       proxy_pass $upstream_proto://$upstream_app:$upstream_port;
   }
   ```

3. Restart SWAG.

For a different path, change `BASE_PATH` and both `location` lines to match.

### Other reverse proxies

Forward requests to port `8080` over HTTP. For a subfolder, **do not strip the path prefix**: the container expects to receive `/ssh/...` unchanged.

## CI: GitHub and Gitea Actions

`.github/workflows/docker.yml` builds the image, runs the crypto tests, smoke-tests the container and pushes it. It runs on relevant changes and on manual dispatch. Pull requests are built and tested but not pushed, and pushes happen only from `main`.

Images are tagged `latest` and `<upstream-commit>-<run-number>`.

| Setting | Type | Purpose |
|---|---|---|
| `BASE_PATH` | Variable, optional | Path for CI builds. Defaults to `/`. |
| `REGISTRY` | Variable, optional | Overrides the detected registry. |
| `REGISTRY_USER` | Variable, optional | Login name. Defaults to the user who triggered the run. |
| `REGISTRY_TOKEN` | Secret | Registry token. Usually required on Gitea (`write:package`). |

**GitHub:** images go to `ghcr.io/smokex365/ssh-key-generator-docker` with no extra setup. New packages are private until you change their visibility.

**Gitea:** images go to your Gitea instance's registry. The runner needs Docker with `buildx` and support for Node 24 actions.

The workflow builds only for the runner's CPU architecture. A published image has its base path baked in, so build your own if you need a different one.

To use a published image with Compose, remove the `build:` block and set `image:` to its full name.

## Updating

- **App:** review the upstream changes, then set `APP_REF` in the `Dockerfile` to the new commit SHA. If the build stops with `patch failed`, upstream changed code that `build/patch.mjs` edits.
- **Web server:** bump the `SWS_IMAGE` tag. It does not update on its own.
- **Fully repeatable builds:** append `@sha256:…` digests to `NODE_IMAGE` and `SWS_IMAGE`.

## Security

- Keys are generated in your browser, using the Web Crypto API for RSA and [@noble/ed25519](https://github.com/paulmillr/noble-ed25519) for Ed25519. The app does not upload private keys or passphrases.
- The build runs upstream's crypto tests against real `ssh-keygen`.
- The upstream lockfile is used as is. On 2026-12-13, `pnpm audit --prod` reported 24 advisories for the pinned commit, in `react-router`, `nanoid`, `rollup` and `picomatch`. Their exploitability in this app has not been assessed.
- This image has no authentication. Restrict access at your proxy if it should not be public.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| Key generation fails | The page is being served over plain HTTP. |
| 404 or blank page in a subfolder | `BASE_PATH` doesn't match the proxy path, or the proxy strips the prefix. |
| 502 from the proxy | The containers don't share a network, or the container name differs. |
| Old page after a change | Reload once more, or clear the site's service worker. |
| 404 for `api/github-stars` | Expected. The star badge needs a Cloudflare function that isn't included. |
| Registry push denied | `REGISTRY_TOKEN` is missing or lacks package write access. |

## Browser support

As listed by upstream: Chrome 90+, Firefox 90+, Safari 15+ and Edge 90+.

## AI / LLM use

The `Dockerfile`, build scripts, GitHub/Gitea workflow and this README were generated with **Claude**, an AI model by Anthropic, at the maintainer's direction. This disclosure covers this repository's packaging, not the upstream application.

What was checked in the AI's sandbox:

- `docker build` for `/` and a subfolder path, using **local stand-ins** for the official base images.
- Browser tests through nginx covering key generation, navigation, languages, images and offline use.
- The workflow's shell steps against a local registry, **not** on a real GitHub or Gitea runner.

AI-generated code can contain mistakes. Since this tool handles SSH keys, review the build files before relying on it.

## License

MIT. See [LICENSE](LICENSE). The upstream application is also MIT-licensed, © its authors.

## Acknowledgments

- [Fechin/ssh-key-generator](https://github.com/Fechin/ssh-key-generator), the application itself
- [Static Web Server](https://github.com/static-web-server/static-web-server)
- [@noble/ed25519](https://github.com/paulmillr/noble-ed25519)
- [shadcn/ui](https://ui.shadcn.com/) and [Lucide Icons](https://lucide.dev/)
