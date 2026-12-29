// Turns the drawings in the mockups into the pictures the game uses, in assets/look.
// Run it with: mise run art
//
// It needs Bun and Chrome, and only to change the art. The game itself doesn't need either.
import { join, normalize } from 'node:path'
import { tmpdir } from 'node:os'
import { mkdtemp, rm } from 'node:fs/promises'

const here = import.meta.dir, mockups = join(here, '../mockups'), out = join(here, '../../../assets/look'), debug = join(here, '../../../scenarios/look')
const chrome = process.env.CHROME ?? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
const scripts = ['icons', 'kit', 'art', 'people', 'rig', 'cards', 'scene', 'board'].map(f => `/mockups/${f}.js`).concat('/ink.js', '/bake/puppets.js', '/bake/page.js')
const page = `<!doctype html><meta charset="utf-8"><link rel="stylesheet" href="/mockups/kit.css"><body><div id="game"></div><script>onerror = (what, file, line) => { fetch('/done' + location.search + '&wrong=' + encodeURIComponent(what + ' at ' + file + ':' + line)) }</script>${scripts.map(s => `<script ${s.endsWith("page.js") ? "type=module" : ""} src="${s}"></script>`).join('')}`

// The ink drawings share some names with the older ones, so they're kept to themselves, apart from what the build uses.
const ink = async () => `const { WHO, PLACES, vault, CARD_ART, cardArt, SCENES, place, ITEM_ART, itemArt, PLACED_ART, placedArt, SPIRIT_ART, spiritArt } = (() => {\n${(await Promise.all(['ink', 'people', 'foes', 'rooms', 'cards', 'shields', 'aegis', 'places', 'things', 'spirits'].map(f => Bun.file(join(mockups, `ink/${f}.js`)).text()))).join('\n')}\nreturn { WHO, PLACES, vault, CARD_ART, cardArt, SCENES, place, ITEM_ART, itemArt, PLACED_ART, placedArt, SPIRIT_ART, spiritArt }\n})()`

const jobs = process.argv[2]?.split(',') ?? ['equipment', 'symbols', 'spirits', 'debug', 'cards', 'missing', 'placed', 'things', 'inked', 'inked_too', 'inked_halls', 'inked_places']
const finished = new Map(jobs.map(j => [j, Promise.withResolvers()]))
let saved = 0
const server = Bun.serve({
  port: 0, hostname: 'localhost',
  async fetch(request) {
    const url = new URL(request.url), at = normalize(url.pathname)
    if (at === '/') return new Response(page, { headers: { 'content-type': 'text/html' } })
    if (at === '/ink.js') return new Response(await ink(), { headers: { 'content-type': 'text/javascript' } })
    if (at === '/save') {
      const name = normalize('/' + url.searchParams.get('to')), to = name.startsWith('/debug/') ? join(debug, name.slice(7)) : join(out, name)
      await Bun.write(to, await request.bytes())
      saved++
      return new Response('ok')
    }
    if (at === '/done') {
      const wrong = url.searchParams.get('wrong'), job = finished.get(url.searchParams.get('job'))
      wrong ? job.reject(new Error(wrong)) : job.resolve()
      return new Response('ok')
    }
    const file = Bun.file(at.startsWith('/mockups/') ? join(mockups, at.slice(9)) : join(here, at.replace(/^\/bake\//, '')))
    return await file.exists() ? new Response(file) : new Response('no', { status: 404 })
  },
})
const bake = async job => {
  const profile = await mkdtemp(join(tmpdir(), 'knifedrop-bake-'))
  const browser = Bun.spawn([chrome, '--headless=new', '--no-first-run', '--disable-gpu', `--user-data-dir=${profile}`, '--remote-debugging-port=0', `${server.url}?job=${job}`], { stdout: 'ignore', stderr: 'ignore' })
  const late = setTimeout(() => finished.get(job).reject(new Error(`${job} took too long`)), 45_000)
  try { await finished.get(job).promise } finally {
    clearTimeout(late)
    browser.kill()
    await browser.exited
    await rm(profile, { recursive: true, force: true }).catch(() => {})
  }
}
const results = await Promise.allSettled(jobs.map(bake))
server.stop(true)
for (const [i, r] of results.entries()) if (r.status === 'rejected') console.error(`${jobs[i]}: ${r.reason.message}`)
console.log(`Saved ${saved} files in assets/look and scenarios/look`)
process.exit(results.some(r => r.status === 'rejected') ? 1 : 0)
