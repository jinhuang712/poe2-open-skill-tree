// Opens pages of poe2-tree without a window, and reports errors, requests and what a user would do with them.
//   node check_page.js tree.html planner.html website-folder … [--shot PREFIX]
// It needs Google Chrome and the global package @playwright/cli.
const { execSync, execFileSync } = require('child_process')
const path = require('path')
const fs = require('fs')
const os = require('os')
const { loseImage, serve } = require('./check_site.js')

const root = execSync('npm root -g').toString().trim()
const { chromium, webkit, devices, errors } = require(path.join(root, '@playwright/cli/node_modules/playwright'))
const words = process.argv.slice(2), at = words.indexOf('--shot')
const shot = at < 0 ? null : words.splice(at, 2)[1]
const inTurn = (list, run) => list.reduce((before, item) => before.then(() => run(item)), Promise.resolve())
const LEAST_MAP = .7 // the part of a phone that the tree must keep
const LONGEST_FRAME = 100 // milliseconds to draw the whole tree, with the work of the graphics process
const TRAVEL = 3000 // milliseconds in which the map must reach a passive
const PLAN = /id="plan">(.*?)<\/script>/s

/** Return where some passives stand in the window: notables that no panel covers, first a taken one and then others. */
const targets = page => page.evaluate(() => {
  const box = canvas.getBoundingClientRect(), taken = takenAt(current.count)
  const place = n => ({ name: n.name, x: box.width / 2 + (n.x - view.x) * view.scale, y: box.height / 2 + (n.y - view.y) * view.scale })
  const free = p => document.elementFromPoint(p.x, p.y) === canvas
  const list = nodes.filter(n => n.kind === 'notable').map(n => Object.assign(place(n), { taken: taken.has(n) })).filter(free)
  return [...list.filter(p => p.taken).slice(0, 1), ...list.filter(p => !p.taken).slice(0, 2)]
})
const tip = page => page.evaluate(() => $('tip').hidden ? '' : $('tip').querySelector('strong').textContent)

/** Move the mouse over passives, before and after a click. Every one must show its own tip, and the tip must go with the pointer. */
async function hover(page, wrong) {
  await page.evaluate(() => { const n = current.points.findLast(p => p.n.kind === 'notable')?.n ?? start; Object.assign(view, centred(n, .2)); redraw() })
  const list = await targets(page)
  if (list.length < 2) wrong.push('too few passives in the window')
  const visit = round => inTurn(list, async p => {
    await page.mouse.move(p.x, p.y, { steps: 3 })
    if (await tip(page) !== p.name) wrong.push(`no tip of ${p.name} ${round} a click`)
  })
  await visit('before')
  await page.mouse.click(list[0].x, list[0].y)
  await visit('after')
  await page.keyboard.press('Escape')
  await page.hover('#whole')
  if (await tip(page)) wrong.push('the tip stays when the pointer leaves')
}

/** Take a second way to a passive and give the first one back, several times. The order must stay playable. This runs in the page. */
function tryOrder() {
  const least = memory().past, found = []
  const broken = () => { const done = new Set(starts()); return current.points.find(({ n }) => { const joined = [...n.near].some(m => done.has(m)); done.add(n); return !joined })?.n }
  const near = n => [...n.near].filter(m => around(m).has(m)), rings = nodes.filter(n => !around(n).has(n) && !n.ascendancy && visible(n) && near(n).length > 1)
  for (const n of rings.slice(0, 10)) {
    add(n)
    const beyond = new Set(near(n).flatMap(near).filter(m => m !== n && m.kind !== 'start'))
    for (const m of beyond) { // on the other side of the ring
      remove(m)
      if (broken()) found.push(`without ${m.name}, the order cannot reach ${broken().name}`)
      undo()
    }
    undo()
  }
  while (memory().past > least) undo()
  changed()
  return found
}

/** Change points like a user, take the changes back, and use the switches. */
async function edit(page, wrong) {
  wrong.push(...await page.evaluate(tryOrder))
  const problems = await page.evaluate(() => {
    const before = JSON.stringify(snapshot()), { past } = memory(), found = [], has = n => around(n).has(n)
    const joinedNow = () => { const all = reach(new Set(starts())); return current.points.every(p => all.has(p.n)) }
    const free = nodes.find(n => n.kind === 'notable' && !has(n) && way(around(n), n)?.length > 0)
    act(free)
    if (!has(free)) found.push(`could not take ${free.name}`)
    if (!joinedNow()) found.push('the points are not joined')
    act(free)
    if (has(free)) found.push(`could not give ${free.name} back`)
    while (memory().past > past) undo()
    changed()
    if (JSON.stringify(snapshot()) !== before) found.push('undo does not restore the points')
    return found
  })
  wrong.push(...problems)
  await chooseAttributes(page, wrong)
  const shown = () => page.evaluate(() => ['#bar', '.panel'].map(id => getComputedStyle(document.querySelector(id))).map(s => s.display !== 'none' && s.visibility !== 'hidden'))
  await page.click('#order')
  if ((await shown())[0]) wrong.push('the bar stays without an order')
  await page.click('#order')
  await page.click('#hide')
  await page.waitForTimeout(350)
  if ((await shown()).some(Boolean)) wrong.push('the panels do not hide')
  await page.keyboard.press('h')
  await page.waitForTimeout(350)
  if (!(await shown()).every(Boolean)) wrong.push('the panels do not come back')
}

/** Return where a taken passive with any attribute stands in the window, or null. A new one must not ask for its attribute. This runs in the page. */
function openAttribute() {
  const taken = () => attributes(true).at(-1), free = nodes.find(n => n.any && !around(n).has(n) && way(around(n), n)?.length > 0)
  if (!taken()) act(free)
  const n = taken(), box = canvas.getBoundingClientRect()
  if (!n || !$('choice').hidden) return null
  Object.assign(view, centred(n, .4))
  redraw()
  return { x: box.width / 2 + (n.x - view.x) * view.scale, y: box.height / 2 + (n.y - view.y) * view.scale }
}
/** Choose an attribute at one passive and at all others, and leave them open again. */
async function chooseAttributes(page, wrong) {
  const { past, before } = await page.evaluate(() => ({ past: memory().past, before: JSON.stringify(snapshot()) }))
  const counts = () => page.evaluate(() => [attributes(true).length, attributes(false).length]), spot = await page.evaluate(openAttribute)
  if (!spot) return wrong.push('a new point asks for its attribute')
  const [open, chosenBefore] = await counts(), pick = async k => { await page.mouse.click(spot.x, spot.y); await page.click(`#choice [data-pick="${k}"]`) }
  await pick(2)
  await page.mouse.move(spot.x + 90, spot.y + 90)
  await page.mouse.move(spot.x, spot.y, { steps: 3 })
  if (await tip(page) !== '智慧') wrong.push(`the tip says ${await tip(page)} after the choice of 智慧`)
  await pick('any')
  if (`${await counts()}` !== `${[open, chosenBefore]}`) wrong.push('a choice cannot be left open again')
  await page.click('[data-tab=totals]')
  await page.click('[data-all="0"]')
  if ((await counts())[0] || !(await page.textContent('#sheet')).includes('力量')) wrong.push('the button does not choose an attribute for all points')
  await page.click('[data-all=""]')
  if ((await counts())[1]) wrong.push('the button does not open all attributes again')
  await page.evaluate(least => { while (memory().past > least) undo(); changed() }, past)
  if (await page.evaluate(() => JSON.stringify(snapshot())) !== before) wrong.push('undo does not restore the attributes')
}

/** Return a passive that a point of the ascendancy opens. This runs in the page. */
function openedBy([id, k]) {
  const start = byId.get(tree.opens[id]?.[k].start), behind = (tree.gates[id] ?? []).map(i => byId.get(i))
  return [...start?.near ?? [], ...behind].find(n => n.kind !== 'start')?.id
}
/** Take a point of the ascendancy that gives points or opens passives. This runs in the page. */
function takeOpener([id, k]) {
  const wrong = [], n = byId.get(id)
  clear()
  if (add(n)) wrong.push(`could not take ${n.name}`)
  if (options(n).length) choose(n, k)
  if (tree.opens[id]?.[k].bonus > bonus()) wrong.push(`${n.name} gives no points`)
  return wrong
}
/** Take a passive that a point of the ascendancy opens, and give that point back. This runs in the page. */
function useOpener([id, k, goalId]) {
  const wrong = [], n = byId.get(id), goal = byId.get(goalId), taken = () => around(goal).has(goal)
  if (add(goal) || !taken()) wrong.push(`${n.name} does not open ${goal.name}`)
  if (tree.opens[id]?.[k].start && current.points.length > 1) wrong.push(`the start of ${n.name} costs points`)
  remove(n)
  if (taken()) wrong.push(`${goal.name} stays without ${n.name}`)
  return wrong
}
/** Take all points of a group that exclude each other. This runs in the page. */
function tryRivals(group) {
  clear()
  const list = group.map(id => byId.get(id))
  list.forEach(n => add(n))
  return list.filter(n => around(n).has(n)).length === 1 ? [] : ['rivals are taken together']
}
/** Try the points of the ascendancy that change the tree, and the points that exclude each other. */
async function special(page, wrong) {
  const { past, points, groups } = await page.evaluate(() => ({ past: memory().past, points: Object.keys({ ...tree.opens, ...tree.gates }).flatMap(id => (tree.opens[id] ?? [null]).map((_, k) => [Number(id), k])), groups: tree.either }))
  await inTurn(points, async point => {
    wrong.push(...await page.evaluate(takeOpener, point))
    const goal = await page.evaluate(openedBy, point)
    if (goal) wrong.push(...await page.evaluate(useOpener, [...point, goal]))
  })
  await inTurn(groups, async group => wrong.push(...await page.evaluate(tryRivals, group)))
  await page.evaluate(least => { while (memory().past > least) undo(); changed() }, past)
}

/** Save the page, and return the copy with the points that it must hold. */
async function save(page, wrong) {
  const [saved] = await Promise.all([page.waitForEvent('download'), page.click('#save')])
  const copy = fs.readFileSync(await saved.path(), 'utf8'), points = text => JSON.stringify(JSON.parse(text).points)
  if (points(copy.match(PLAN)[1]) !== await page.evaluate(() => JSON.stringify(snapshot().points))) wrong.push('the saved page holds other points')
  return copy
}

/** Touch passives: every one must show its tip, and the tip must not lie on it. */
async function touch(page, device, wrong) {
  await page.evaluate(() => { Object.assign(view, centred(current.points.findLast(p => p.n.kind === 'notable')?.n ?? start, .2)); redraw() })
  const inside = ({ x, y }, box) => x > box.x && x < box.x + box.width && y > box.y && y < box.y + box.height
  await inTurn(await targets(page), async goal => {
    await page.evaluate(() => pin(null)) // the tip of the last passive may lie on this one
    await page.touchscreen.tap(goal.x, goal.y)
    if (await tip(page) !== goal.name) wrong.push(`a touch on ${goal.name} shows no tip on an ${device}`)
    else if (inside(goal, await page.locator('#tip').boundingBox())) wrong.push(`the tip hides ${goal.name} on an ${device}`)
  })
}

/** Go through the points with the buttons beside the slider, and look at the names of the stages. */
async function followOnPhone(page, device, wrong) {
  await page.tap('[data-tab=core]')
  await page.touchscreen.tap(20, 90) // a touch on the map closes the list too
  await page.waitForTimeout(100)
  const boxes = await page.evaluate(() => [...document.querySelectorAll('.stops button')].map(b => b.getBoundingClientRect()).map(b => [b.left, b.right]))
  if (boxes.some(([left], k) => k > 0 && left < boxes[k - 1][1] - 1)) wrong.push(`the names of the stages lie on each other on an ${device}`)
  const count = () => page.evaluate(() => current.count), last = await count()
  await page.tap('#back')
  if (await count() !== last - 1 || !await tip(page)) wrong.push(`the button for the last point does not work on an ${device}`)
  await page.tap('#ahead')
}

/** Draw the whole tree some times, and return the milliseconds of the fastest frame. Reading a pixel waits for the graphics process. This runs in the page. */
function timeFrame() {
  const times = [], before = { ...view }
  Object.assign(view, fit(nodes, 1200))
  for (let k = 0; k < 8; k++) {
    const began = performance.now()
    draw()
    ctx.getImageData(0, 0, 1, 1)
    times.push(performance.now() - began)
  }
  Object.assign(view, before)
  return Math.min(...times)
}

/** Read a page on a phone: the tip after a touch, the lists and the slider. Changing a plan on a phone is not promised. */
async function readOnPhone(browser, place, wrong, device) {
  const context = await browser.newContext({ ...devices[device], reducedMotion: 'reduce' }), page = await context.newPage()
  await page.goto(place)
  await page.waitForSelector('body.ready', { timeout: 15000 })
  if (await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)) wrong.push(`the page is wider than an ${device}`)
  await touch(page, device, wrong)
  const share = await page.evaluate(() => (innerHeight - room.top - room.bottom) * (innerWidth - room.left - room.right) / innerHeight / innerWidth)
  if (share < LEAST_MAP) wrong.push(`the tree has only ${Math.round(share * 100)} % of an ${device}`)
  if (await page.evaluate(() => current.ordered) !== await page.isVisible('#slider')) wrong.push('a phone shows the slider wrongly')
  await page.tap('[data-tab=totals]')
  if (!await page.isVisible('#sheet')) wrong.push('a tab opens no list on a phone')
  await page.tap('[data-tab=totals]')
  if (await page.isVisible('#sheet')) wrong.push('the list does not close on a phone')
  if (await page.isVisible('#slider')) await followOnPhone(page, device, wrong)
  await context.close()
}

/** Save a page without its order, and ask that copy for an order. It must start at the class. */
async function forgetOrder(page, copy, ready, wrong) {
  const place = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'tree-')), 'loose.html')
  fs.writeFileSync(place, copy.replace(PLAN, (whole, text) => { const plan = JSON.parse(text); return whole.replace(text, () => JSON.stringify({ ...plan, ordered: false, stages: [{ ...plan.stages.at(-1), end: plan.points.length }], points: plan.points.toSorted((a, b) => a[0] - b[0]) }).replaceAll('<', '\\u003c')) }))
  await ready(`file://${place}`)
  const far = await page.evaluate(() => {
    set({ ordered: true })
    const done = new Set(starts())
    return current.points.filter(({ n }) => { const near = [...n.near].some(m => done.has(m)); done.add(n); return !near }).length
  })
  if (far) wrong.push(`${far} points have no way to them in a new order`)
  fs.rmSync(path.dirname(place), { recursive: true })
}

/** Open a saved page like a reader who got it, on a computer and on a phone. */
async function reopen(phones, page, copy, ready, wrong) {
  const second = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'tree-')), 'copy.html')
  fs.writeFileSync(second, copy)
  await ready(`file://${second}`)
  if (await page.evaluate(() => mode.editing || Boolean(plan.draft))) wrong.push('the saved page opens as a draft')
  await Promise.all(['iPhone 13', 'iPhone 13 landscape'].map(device => readOnPhone(phones, `file://${second}`, wrong, device)))
  fs.rmSync(path.dirname(second), { recursive: true })
}

async function usePage(page, wrong) {
  await inTurn(['core', 'totals', 'ascendancy', 'order'], async tab => { if (await page.isVisible(`[data-tab=${tab}]`)) await page.click(`[data-tab=${tab}]`) })
  await page.fill('#query', '伤害')
  if (!parseInt(await page.textContent('#hits'))) wrong.push('the search finds nothing')
  await page.click('#results .step')
  await page.waitForFunction(() => { const goal = centred(look.pinned, view.scale); return Math.hypot(goal.x - view.x, goal.y - view.y) < 1 }, null, { timeout: TRAVEL }).catch(error => {
    if (!(error instanceof errors.TimeoutError)) throw error
    wrong.push('a found passive does not come to the middle')
  })
  await page.fill('#query', '')
  await page.keyboard.press('Escape')
  await hover(page, wrong)
  await page.click('#edit')
  await edit(page, wrong)
  await special(page, wrong)
  return save(page, wrong)
}

/** Compare the trees that the planner joins with those that the command line writes for every character. */
async function compare(page, wrong) {
  const folder = fs.mkdtempSync(path.join(os.tmpdir(), 'poe2-')), tool = path.join(folder, 'poe2-tree')
  execFileSync('go', ['build', '-o', tool, './cmd/poe2-tree'], { cwd: __dirname })
  const run = (...args) => execFileSync(tool, args, { cwd: folder }).toString()
  const characters = run('classes').trim().split('\n').flatMap(line => {
    const [name, ...inner] = [...line.matchAll(/（([^）]+)）/g)].map(m => m[1])
    return ['', ...inner].map(ascendancy => [name, ascendancy])
  })
  const sorted = (_, v) => v && typeof v === 'object' && !Array.isArray(v) ? Object.fromEntries(Object.entries(v).toSorted(([a], [b]) => a < b ? -1 : 1)) : v
  await inTurn(characters, async ([name, ascendancy]) => {
    const file = `${name}-${ascendancy}`
    run('new', `${file}.json`, name, ...ascendancy ? [ascendancy] : [])
    run('html', `${file}.json`)
    const tree = JSON.parse(fs.readFileSync(path.join(folder, `${file}.html`), 'utf8').match(/id="tree">(.*?)<\/script>/s)[1])
    const own = await page.evaluate(([c, a]) => JSON.stringify(pageOf(c, a).tree), [name, ascendancy])
    if (JSON.stringify(JSON.parse(own), sorted) !== JSON.stringify(tree, sorted)) wrong.push(`another tree for ${name} ${ascendancy}`)
  })
  fs.rmSync(folder, { recursive: true })
}

/** Make a plan in the planner with real clicks, load the page again, and change the ascendancy. */
async function usePlanner(page, wrong) {
  await compare(page, wrong)
  await page.click('.door[data-class=Shadow]')
  await page.click('.door[data-class=Shadow] [data-ascendancy=Assassin]')
  await page.waitForSelector('body.ready')
  const [goal] = await targets(page), count = () => page.evaluate(() => current.points.length)
  await page.mouse.move(goal.x, goal.y)
  await page.mouse.click(goal.x, goal.y)
  const points = await count()
  if (!points) wrong.push(`a click does not take ${goal.name}`)
  await page.mouse.click(goal.x, goal.y, { button: 'right' })
  if (await count() !== points) wrong.push('the right button changes points')
  await edit(page, wrong)
  await page.reload()
  await page.waitForSelector('body.ready')
  if (await count() !== points) wrong.push('the points are gone after the page loads again')
  const chosen = await page.evaluate(() => { chooseAll(1); changed(); return attributes(false).length })
  await page.click('#leave')
  await page.click('[data-ascendancy=Infiltrator]')
  await page.waitForSelector('body.ready')
  await page.reload() // without any change
  await page.waitForSelector('body.ready')
  if (await page.evaluate(() => attributes(false).length) !== chosen) wrong.push('another ascendancy does not keep the attributes')
  if (await count() !== points || !await page.evaluate(() => tree.ascendancy === '潜行者')) wrong.push('another ascendancy does not keep the points')
  await forgetPlan(page, wrong)
  await hover(page, wrong)
  await page.click('#undo') // the click of hover() gave a point back
  if (await count() !== points) wrong.push('the undo button does not restore the points')
  return save(page, wrong)
}

/** Delete plans in the list of the planner, get one back, and open the plan that is left. */
async function forgetPlan(page, wrong) {
  await page.click('#leave')
  const kept = () => page.evaluate(() => Object.keys(JSON.parse(localStorage.getItem('poe2-open-skill-tree'))).length), all = await kept()
  await page.locator('.remove').first().dblclick()
  if (all !== 2 || await kept() !== all) wrong.push('a double click on the button deletes a plan for good')
  await page.locator('.remove').first().click()
  if (await kept() !== all - 1 || !await page.isVisible('[data-restore]')) wrong.push('a plan cannot be deleted or not be restored')
  await page.click('[data-open]')
  await page.waitForSelector('body.ready')
}

const isSite = file => fs.statSync(file).isDirectory()

async function check(browser, phones, file) {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce' }), page = await context.newPage(), wrong = []
  const site = isSite(file) ? await serve(path.resolve(file)) : null, own = url => site && url.startsWith(site.address)
  page.on('pageerror', e => wrong.push(`error: ${e.message}`))
  page.on('console', m => m.type() === 'error' && !m.text().includes('ERR_FAILED') && wrong.push(`console: ${m.text()}`)) // loseImage() causes that one
  page.on('request', r => /^https?:/.test(r.url()) && !own(r.url()) && wrong.push(`request: ${r.url()}`))
  page.on('dialog', d => d.accept())
  const ready = async place => {
    await page.goto(place)
    await page.waitForSelector('body.ready, #classes .door', { timeout: 15000 })
  }
  try {
    await ready(site?.address ?? `file://${path.resolve(file)}`)
    if (site) await loseImage(page, wrong)
    if (shot) await page.screenshot({ path: `${shot}-${path.basename(file, '.html')}.png` })
    const copy = await (await page.isVisible('#classes') ? usePlanner : usePage)(page, wrong)
    await reopen(phones, page, copy, ready, wrong)
    await forgetOrder(page, copy, ready, wrong)
  } catch (error) {
    wrong.push(error.message.split('\n')[0])
  }
  await context.close()
  site?.server.close()
  console.log(`${path.basename(file)}: ${wrong.length ? wrong.join('; ') : 'ok'}`)
  return wrong.length
}

/** Time the first page that shows a tree, alone, because pages that are open together slow each other. Return 1 when it is slow. */
async function timeAlone(phones, files) {
  const page = await (await phones.newContext({ ...devices['iPhone 13'], reducedMotion: 'reduce' })).newPage()
  const file = files.find(f => !isSite(f) && !fs.readFileSync(f, 'utf8').includes('id="classes"'))
  if (!file) return 0
  await page.goto(`file://${path.resolve(file)}`)
  await page.waitForSelector('body.ready')
  const frame = Math.round(await page.evaluate(timeFrame)), slow = frame > LONGEST_FRAME
  console.log(`${path.basename(file)}: a frame of the whole tree takes ${frame} ms on a phone${slow ? `, more than ${LONGEST_FRAME}` : ''}`)
  return Number(slow)
}

async function main() {
  const files = [...words]
  const browser = await chromium.launch({ channel: 'chrome' })
  const phones = await webkit.launch().catch(error => { // the engine of Safari
    if (!error.message.includes("Executable doesn't exist")) throw error
    console.log('without WebKit, Chrome stands in for the phone: npx playwright install webkit')
    return browser
  })
  let bad = 0
  const work = async () => { // each worker takes the next file when it is done
    const file = words.shift()
    if (!file) return
    bad += await check(browser, phones, file)
    await work()
  }
  await Promise.all([work(), work(), work(), work()])
  bad += await timeAlone(phones, files)
  await Promise.all([browser.close(), phones.close()])
  process.exitCode = bad ? 1 : 0
}
main()
