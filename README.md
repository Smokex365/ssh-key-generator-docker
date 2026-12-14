## This is 90% AI; just a warning. I'll review things later and determine whether I want to maintain it and clean it up.

# ssh-key-generator-docker

A hardened, self-hosted Docker build of [Fechin/ssh-key-generator](https://github.com/Fechin/ssh-key-generator), a free, open-source SSH key generator that runs entirely in your browser. Generate Ed25519 or RSA keys. Your private keys never leave your device.

![SSH Key Generator](https://raw.githubusercontent.com/Fechin/ssh-key-generator/c182edee2a4b83278d82c3aad44dc2c987e57e16/public/og.webp)

## How this differs from upstream

- **No analytics or ads.** Google Analytics and the ad loaders are removed at build time.
-   - pending review
- **Minimal runtime.** A `scratch` image holding only a small Go web server (standard library only, in `server/`) and the site. No shell or package manager.
- **Non-root,** and works with a read-only filesystem and all capabilities dropped.
- **Strict Content Security Policy.** Scripts and connections are limited to your own host.
- **Pinned source.** Upstream is fetched at a specific commit, and dependencies come from its lockfile.
- **One image for subdomain or subfolder.** The URL path is set when the container starts, with `BASE_PATH`.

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
├── Dockerfile                    # App build, server build, runtime
├── build/
│   ├── patch.mjs                 # Removes trackers, adds base path support
│   └── config.mjs                # Fails the build on links outside the base path
├── server/
│   ├── main.go                   # Web server
│   ├── main_test.go              # Server tests, run during the build
│   └── go.mod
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

## Configuration

One runtime setting:

| Variable | Default | Purpose |
|---|---|---|
| `BASE_PATH` | `/` | URL path the app is served under, such as `/ssh/`. Letters, digits, `-` and `_` per segment. |

```bash
docker run -e BASE_PATH=/ssh/ ...   # then open http://localhost:8080/ssh/
```

The server loads the site into memory at start-up and fills in the path there, so the filesystem can stay read-only. Restart or recreate the container to change it.

Build arguments:

| Argument | Default | Purpose |
|---|---|---|
| `APP_REF` | Pinned in `Dockerfile` | Full commit SHA of the upstream app. |
| `NODE_IMAGE` | `node:24-alpine` | App build stage image. |
| `GO_IMAGE` | `golang:1.27-alpine` | Server build stage image. |

## Deployment

The examples use [SWAG](https://docs.linuxserver.io/general/swag/), with the app on a Docker network shared with the proxy. No port needs to be published.

| | Subdomain | Subfolder |
|---|---|---|
| Example URL | `https://ssh.example.com/` | `https://example.com/ssh/` |
| `BASE_PATH` | `/` | `/ssh/` |
| Image | Same | Same |
| Browser isolation | Own origin | Shares an origin with other apps on the host |

A **subdomain is recommended** for a key generator. In a subfolder, a compromised app on the same hostname could tamper with this one.

### Docker Compose

Save as `compose.yaml` in the repository root:

```yaml
services:
  ssh-keygen-web:
    build: .
    image: ssh-keygen-web
    container_name: ssh-keygen-web
    environment:
      BASE_PATH: ${BASE_PATH:-/}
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

1. Start the app with the path (add `--build` on first run):

   ```bash
   BASE_PATH=/ssh/ docker compose up -d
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

For a different path, change `BASE_PATH` and both `location` lines to match. To serve a subdomain and a subfolder at the same time, run two containers from the same image with different names and `BASE_PATH` values.

### Other reverse proxies

Forward requests to port `8080` over HTTP. For a subfolder, **do not strip the path prefix**: the container expects to receive `/ssh/...` unchanged.

## CI: GitHub and Gitea Actions

`.github/workflows/docker.yml` builds one image, runs the crypto and server tests, smoke-tests it at both `/` and `/ssh/`, and pushes it. It runs on relevant changes and on manual dispatch. Pull requests are built and tested but not pushed, and pushes happen only from `main`.

Images are tagged `latest` and `<upstream-commit>-<run-number>`.

| Setting | Type | Purpose |
|---|---|---|
| `REGISTRY` | Variable, optional | Overrides the detected registry. |
| `REGISTRY_USER` | Variable, optional | Login name. Defaults to the user who triggered the run. |
| `REGISTRY_TOKEN` | Secret | Registry token. Usually required on Gitea (`write:package`). |

**GitHub:** images go to `ghcr.io/smokex365/ssh-key-generator-docker` with no extra setup. New packages are private until you change their visibility.

**Gitea:** images go to your Gitea instance's registry. The runner needs Docker with `buildx` and support for Node 24 actions.

The workflow builds only for the runner's CPU architecture. A published image works with any path through `BASE_PATH`.

To use a published image with Compose, remove the `build:` line and set `image:` to its full name.

## Updating

- **App:** review the upstream changes, then set `APP_REF` in the `Dockerfile` to the new commit SHA. If the build stops with `patch failed`, upstream changed code that `build/patch.mjs` edits.
- **Web server:** rebuild to pick up Go patch releases (run the workflow manually). Bump `GO_IMAGE` when its Go version leaves support.
- **Fully repeatable builds:** append `@sha256:…` digests to `NODE_IMAGE` and `GO_IMAGE`.

## Security

- Keys are generated in your browser, using the Web Crypto API for RSA and [@noble/ed25519](https://github.com/paulmillr/noble-ed25519) for Ed25519. The app does not upload private keys or passphrases.
- The build runs upstream's crypto tests against real `ssh-keygen`.
- The web server is custom code written for this repository. It serves only files loaded at start-up and accepts only `GET` and `HEAD`. It has unit tests but no independent security review.
- The upstream lockfile is used as is. On 2026-12-13, `pnpm audit --prod` reported 24 advisories for the pinned commit, in `react-router`, `nanoid`, `rollup` and `picomatch`. Their exploitability in this app has not been assessed.
- This image has no authentication. Restrict access at your proxy if it should not be public.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| Key generation fails | The page is being served over plain HTTP. |
| 404 or blank page in a subfolder | `BASE_PATH` doesn't match the proxy path, or the proxy strips the prefix. |
| Container exits at start | Check `docker logs` for an invalid `BASE_PATH`, or raise the memory limit. |
| 502 from the proxy | The containers don't share a network, or the container name differs. |
| Old page after a change | Reload once more, or clear the site's service worker. |
| 404 for `api/github-stars` | Expected. The star badge needs a Cloudflare function that isn't included. |
| Registry push denied | `REGISTRY_TOKEN` is missing or lacks package write access. |

## Browser support

As listed by upstream: Chrome 90+, Firefox 90+, Safari 15+ and Edge 90+.

## AI / LLM use

The `Dockerfile`, build scripts, web server, GitHub/Gitea workflow and this README were generated with **Claude**, an AI model by Anthropic, at the maintainer's direction. This disclosure covers this repository's packaging, not the upstream application.

What was checked in the AI's sandbox:

- `docker build`, using **local stand-ins** for the official base images.
- Server unit tests.
- Browser tests of one image at `/`, `/ssh/` and `/tools/ssh/` through nginx, covering key generation, navigation, languages, images and offline use.
- The workflow's shell steps against a local registry, **not** on a real GitHub or Gitea runner.

AI-generated code can contain mistakes. Since this tool handles SSH keys, review the build files before relying on it.

## License

MIT. See [LICENSE](LICENSE). The upstream application is also MIT-licensed, © its authors.

## Acknowledgments

- [Fechin/ssh-key-generator](https://github.com/Fechin/ssh-key-generator), the application itself
- [Go](https://go.dev), used for the web server
- [@noble/ed25519](https://github.com/paulmillr/noble-ed25519)
- [shadcn/ui](https://ui.shadcn.com/) and [Lucide Icons](https://lucide.dev/)
