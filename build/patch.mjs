// Patches the upstream source before building. Every edit must match, so an
// upstream change fails the build instead of silently producing a broken image.
import fs from 'node:fs'

const base = process.env.BASE_PATH || '/'
if (!/^\/([A-Za-z0-9_-]+\/)*$/.test(base)) {
  throw new Error(`BASE_PATH must be "/" or look like "/ssh/", got "${base}"`)
}

function edit(file, find, replacement) {
  const text = fs.readFileSync(file, 'utf8')
  const found = typeof find === 'string' ? text.includes(find) : text.search(find) !== -1
  if (!found) throw new Error(`patch failed: ${file}: ${find}`)
  fs.writeFileSync(file, text.replaceAll(find, () => replacement))
}

// Remove Google Analytics and ad loaders
for (const marker of ['<!-- Google Analytics', '<!-- Ad\\.Plus']) {
  edit('index.html', new RegExp(marker + '[\\s\\S]*?</script>', 'g'), '')
}
if (/googletagmanager|doubleclick|googletag/.test(fs.readFileSync('index.html', 'utf8'))) {
  throw new Error('tracker left in index.html')
}

// Vite and PWA manifest
edit('vite.config.ts', "base: '/',", "base: process.env.BASE_PATH || '/',")
edit('vite.config.ts', 'react(),', "react({ jsxImportSource: '@/basepath' }),")
edit('vite.config.ts', "providerImportSource: '@mdx-js/react',",
  "providerImportSource: '@mdx-js/react',\n      jsxImportSource: '@/basepath',")
edit('vite.config.ts', "start_url: '/',", "start_url: process.env.BASE_PATH || '/',")
edit('vite.config.ts', "src: '/favicon/", "src: 'favicon/")
edit('vite.config.ts', 'navigateFallbackAllowlist: [/^\\/$/],',
  "navigateFallbackAllowlist: [new RegExp('^' + (process.env.BASE_PATH || '/') + '$')],")

// Router, prerenderer, language detection, API call
edit('src/main.tsx', '<BrowserRouter>', '<BrowserRouter basename={import.meta.env.BASE_URL}>')
edit('src/entry-server.tsx', '<StaticRouter location={pathname}>',
  '<StaticRouter basename={import.meta.env.BASE_URL} location={import.meta.env.BASE_URL + pathname.slice(1)}>')
edit('src/i18n/languageStore.ts', 'detectLanguageFromPathname(window.location.pathname)',
  "detectLanguageFromPathname(window.location.pathname.replace(import.meta.env.BASE_URL, '/'))")
edit('src/hooks/useGitHubStars.ts', "fetch('/api/github-stars'", "fetch(import.meta.env.BASE_URL + 'api/github-stars'")

// The pages and articles contain many plain <a href="/..."> and <img src="/...">
// tags that Vite and React Router do not rewrite. A small JSX runtime does it.
const prefix = `const base = import.meta.env.BASE_URL
const attrs = { a: 'href', img: 'src', link: 'href' }
function prefix(type, props) {
  const attr = typeof type === 'string' ? attrs[type] : undefined
  const url = attr && props[attr]
  if (typeof url !== 'string' || !url.startsWith('/') || url.startsWith('//') || url.startsWith(base)) return props
  return { ...props, [attr]: base + url.slice(1) }
}
`
fs.mkdirSync('src/basepath', { recursive: true })
fs.writeFileSync('src/basepath/jsx-runtime.js', `import { Fragment, jsx as _jsx, jsxs as _jsxs } from 'react/jsx-runtime'
${prefix}export { Fragment }
export const jsx = (type, props, key) => _jsx(type, prefix(type, props), key)
export const jsxs = (type, props, key) => _jsxs(type, prefix(type, props), key)
`)
fs.writeFileSync('src/basepath/jsx-dev-runtime.js', `import { Fragment, jsxDEV as _jsxDEV } from 'react/jsx-dev-runtime'
${prefix}export { Fragment }
export const jsxDEV = (type, props, ...rest) => _jsxDEV(type, prefix(type, props), ...rest)
`)
