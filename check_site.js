// Helps check_page.js with the planner as a website, which poe2-tree site writes: serves its folder, and takes the network away.
const fs = require('fs')
const http = require('http')
const path = require('path')

const FOUND = 200, MISSING = 404
const TYPES = { '.html': 'text/html; charset=utf-8', '.webp': 'image/webp', '.png': 'image/png', '.jpg': 'image/jpeg' }

/** Serve a folder on this computer. Return the server, which close() ends, and its address. */
async function serve(folder) {
  const server = http.createServer((request, answer) => {
    const name = decodeURIComponent(new URL(request.url, 'http://x').pathname), place = path.join(folder, name.endsWith('/') ? `${name}index.html` : name)
    const found = place.startsWith(folder) && fs.existsSync(place)
    answer.writeHead(found ? FOUND : MISSING, { 'content-type': TYPES[path.extname(place)] ?? 'text/plain', 'cache-control': 'no-store' })
    answer.end(found ? fs.readFileSync(place) : '')
  })
  await new Promise(done => { server.listen(0, '127.0.0.1', done) })
  return { server, address: `http://127.0.0.1:${server.address().port}/` }
}

/** Choose a character while one image is lost. The planner must say so, and must work when the network is back. */
async function loseImage(page, wrong) {
  const lost = route => route.abort(), door = '.door[data-class=Shadow]'
  await page.route('**/art/tree.webp*', lost)
  await page.reload()
  await page.click(door)
  await page.click(`${door} [data-ascendancy=Assassin]`)
  await page.waitForFunction(() => !document.body.inert)
  if (!await page.evaluate(() => document.getElementById('hint')?.textContent.includes('网络断开'))) wrong.push('a lost image is not told')
  await page.unroute('**/art/tree.webp*', lost)
  await page.click(`${door} [data-ascendancy=Assassin]`)
  await page.waitForSelector('body.ready')
  await page.evaluate(() => { history.replaceState(null, '', location.pathname); localStorage.clear() })
  await page.reload()
}

module.exports = { loseImage, serve }
