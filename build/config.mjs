// Fails the build if any page links outside the base path, because such a link
// would break when the app is served from a subfolder.
import fs from 'node:fs'
import path from 'node:path'

const base = process.env.BASE_PATH
for (const name of fs.readdirSync('dist', { recursive: true })) {
  if (!name.endsWith('.html')) continue
  const page = fs.readFileSync(path.join('dist', name), 'utf8')
  for (const [, url] of page.matchAll(/\s(?:href|src)="(\/[^"/][^"]*|\/)"/g)) {
    if (!url.startsWith(base)) throw new Error(`${name}: "${url}" is outside the base path`)
  }
}
