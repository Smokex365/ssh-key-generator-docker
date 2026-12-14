// Verifies the built site and writes the web server config.
import fs from 'node:fs'
import path from 'node:path'
import crypto from 'node:crypto'

const base = process.env.BASE_PATH || '/'

// Fail if any page still links outside the base path
for (const name of fs.readdirSync('dist', { recursive: true })) {
  if (!name.endsWith('.html')) continue
  const page = fs.readFileSync(path.join('dist', name), 'utf8')
  for (const [, url] of page.matchAll(/\s(?:href|src)="(\/[^"/][^"]*|\/)"/g)) {
    if (!url.startsWith(base)) throw new Error(`${name}: "${url}" is outside ${base}`)
  }
}

// CSP hash for each remaining inline script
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
page404 = "/srv/www${base}404.html"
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
