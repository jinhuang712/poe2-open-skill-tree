// The panel, the slider, the tip and the pointer.
import { add, around, byId, choose, chooseAll, clear, current, exported, lossOf, memory, nodes, options, orderLost, plan, redo, remove, set, snapshot, start, tree, undo, way, ascendancyStart } from './tree.js'
import { canvas, centred, drawIcon, fit, loadArt, look, nearest, redraw, resize, room, travel, view, zoom, SIZE } from './map.js'
import { choiceHtml, countHtml, hitsHtml, search, sheetHtml, tallyHtml, tipHtml } from './sheets.js'
import { $, press, say } from './dom.js'
import { drawStops, stageForm } from './stages.js'

const CLOSE = .3, STRIP = 48, STORE = 'poe2-open-skill-tree'
const phone = matchMedia('(max-width: 800px), (max-height: 500px)') // the same rule as in page.css, where the tip has a fixed place
// choosing: the passive whose choice is open; moved: pixels of a drag
const mode = { tab: 'order', editing: Boolean(plan.draft), choosing: null, moved: 0, unsaved: false }

// ---- tips
/** Return where a passive stands on the canvas. */
const at = n => [canvas.clientWidth / 2 + (n.x - view.x) * view.scale, canvas.clientHeight / 2 + (n.y - view.y) * view.scale]
/** Put a box beside a passive, on the side where it hides the fewest passives that a click would change. */
function place(box, n) {
  if (phone.matches) return
  const { clientWidth: width, clientHeight: height } = canvas, { offsetWidth: w, offsetHeight: h } = box, edge = 8
  const [x, y] = at(n), gap = SIZE[n.kind][1] * view.scale + 14, least = x > room.left ? room.left + edge : edge
  const within = ([a, b]) => [Math.max(least, Math.min(a, width - w - edge)), Math.max(edge, Math.min(b, height - h - edge))]
  const spots = [[x + gap, y - h / 2], [x - gap - w, y - h / 2], [x - w / 2, y + gap], [x - w / 2, y - gap - h]].map(within)
  const hides = ([a, b]) => ([c, d]) => c > a - edge && c < a + w + edge && d > b - edge && d < b + h + edge
  const change = [...look.preview, ...look.loss].map(at)
  const cost = spot => change.filter(hides(spot)).length + (hides(spot)([x, y]) ? nodes.length : 0)
  const [left, top] = spots.reduce((a, b) => cost(b) < cost(a) ? b : a)
  box.style.translate = `${Math.round(left)}px ${Math.round(top)}px`
}
/** On a phone, put the tip where it does not hide the passive that a finger touched. page.css gives both classes their places. */
function dock([x, y]) {
  $('tip').classList.toggle('high', y > canvas.clientHeight / 2)
  $('tip').classList.toggle('right', x < canvas.clientWidth / 2)
  $('tip').scrollTop = 0
}
const tipped = () => [look.hovered, look.pinned].find(n => n && n !== mode.choosing)
function placeBoxes() {
  if (tipped()) place($('tip'), tipped())
  if (mode.choosing) place($('choice'), mode.choosing)
}
/** Show the tip of the passive under the pointer, or else of the pinned one. */
function showTip() {
  const n = tipped()
  $('tip').hidden = !n
  if (n) $('tip').innerHTML = tipHtml(n, mode.editing && n === look.hovered)
  redraw()
}
/** Find out what a click on the passive under the pointer would take or give back. */
function foresee() {
  const n = look.hovered, taken = n && mode.editing && around(n).has(n)
  look.loss = taken && !options(n).length ? lossOf(n) : []
  look.preview = n && mode.editing && !taken ? way(around(n), n) ?? [] : []
}
function hover(n) {
  if (n === look.hovered) return
  look.hovered = n
  canvas.classList.toggle('pointing', Boolean(n))
  foresee()
  showTip()
}
function pin(n) {
  look.pinned = n
  showTip()
}
function openChoice(n) {
  mode.choosing = n
  $('choice').hidden = !n
  if (n) $('choice').innerHTML = choiceHtml(n)
  drawIcons()
  showTip()
}

// ---- drawing the panel
function drawIcons() {
  if (!look.ready) return
  document.querySelectorAll('canvas[data-icon]').forEach(icon => drawIcon(icon, byId.get(Number(icon.dataset.icon))))
  document.querySelectorAll('canvas[data-face]').forEach(icon => drawIcon(icon, { kind: 'small', icon: icon.dataset.face }))
}
const stageNow = () => {
  const k = current.stages.findIndex(s => current.count <= s.end)
  return k < 0 ? current.stages.length - 1 : k
}
function drawBar() {
  const { count, points, ordered } = current, last = points.length
  $('bar').hidden = !ordered
  $('tally').hidden = ordered
  $('tally').innerHTML = tallyHtml(current.stages.at(-1))
  if (!ordered || !$('rail').clientWidth) return // an open list hides the bar on a phone
  $('now').innerHTML = countHtml(current.stages[stageNow()], mode.editing)
  $('slider').max = last
  $('slider').value = count
  $('slider').disabled = !last
  $('slider').style.setProperty('--share', `${last ? count / last * 100 : 0}%`)
  $('split').hidden = !mode.editing
  drawStops()
}
function drawControls() {
  const { past, future } = memory()
  document.body.classList.toggle('editing', mode.editing)
  $('order').hidden = !mode.editing
  $('ordered').checked = current.ordered
  $('title').readOnly = !mode.editing
  $('title').value = current.title
  $('saving').hidden = !mode.editing
  $('save').hidden = !mode.editing && !mode.unsaved
  $('edit').hidden = Boolean(plan.draft)
  $('edit').textContent = mode.editing ? '完成修改' : '修改天赋'
  $('undo').disabled = !past
  $('redo').disabled = !future
  $('clear').disabled = !current.points.length && !current.ascendancy.length
  document.querySelector('[data-tab=order]').textContent = current.ordered ? '加点顺序' : '已点天赋'
}
function render() {
  drawControls()
  drawBar()
  $('sheet').innerHTML = sheetHtml(mode.tab, mode.editing)
  if (look.matches.size) $('results').innerHTML = hitsHtml([...look.matches])
  drawIcons()
  redraw()
}
/** Keep the plan in this browser, when the page was opened without a command line. */
function store() {
  mode.unsaved = !plan.draft
  if (!plan.draft) return
  try {
    const all = JSON.parse(localStorage.getItem(STORE) ?? '{}')
    localStorage.setItem(STORE, JSON.stringify({ ...all, [plan.draft]: { plan: snapshot({ forReaders: false }), time: Date.now() } }))
  } catch (error) { // the browser keeps nothing for this file
    if (!(error instanceof DOMException)) throw error
    mode.unsaved = true
  }
}
/** Bring the page up to date after a change of the plan. */
function changed() {
  store()
  foresee()
  showTip()
  render()
}

// ---- what a user does
function act(n) {
  const taken = around(n).has(n), many = options(n).length > 0
  if (taken && many) return openChoice(n)
  const problem = taken ? remove(n) : add(n)
  if (problem) return say(problem)
  if (many && !n.any) openChoice(n) // an attribute can stay open, so nothing asks for it
  changed()
}
function click(n, touch) {
  const second = look.pinned === n
  openChoice(null)
  if (n) dock(at(n))
  if (!n || !mode.editing || (touch && !second)) return pin(n) // the first touch shows the tip, and the second one acts
  pin(touch ? n : null)
  act(n)
}
function pick(k) {
  const n = mode.choosing
  if (k === 'back') remove(n)
  else choose(n, k === 'any' ? null : Number(k))
  openChoice(null)
  changed()
}
function go(value) {
  current.count = value
  render()
}
function save() {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([exported()], { type: 'text/html' }))
  link.download = `${current.title.replace(/[\\/:*?"<>|]/g, ' ').trim() || '天赋树'}.html`
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 10000)
  mode.unsaved = false
  render()
  say(`已导出 ${link.download}，双击就能打开`)
}
function find(text) {
  const hits = search(text), none = text.trim() && !hits.length
  look.matches = new Set(hits)
  $('hits').textContent = text.trim() ? `${hits.length} 个` : ''
  $('results').hidden = !text.trim()
  $('results').innerHTML = none ? '<p class="note">没有找到。换一个词，或者只写一部分，例如「杖」。</p>' : hitsHtml(hits)
  $('results').scrollTop = 0
  drawIcons()
  redraw()
}
/** Show the passive of a row on the map. */
function follow(row) {
  const n = byId.get(Number(row.dataset.id))
  if (Number(row.dataset.end) > current.count) go(Number(row.dataset.end))
  if (phone.matches) closeLists()
  pin(n)
  dock([canvas.clientWidth, 0]) // the passive comes to the middle, where the usual place of the tip leaves it free
  travel(centred(n, Math.max(view.scale, CLOSE)))
}
/** Take or give back one point, and show its passive. */
function stride(step) {
  const count = Math.min(Math.max(current.count + step, 0), current.points.length), n = current.points[count - 1]?.n
  go(count)
  pin(n ?? null)
  if (!n) return
  dock([canvas.clientWidth, 0])
  travel(centred(n, Math.max(view.scale, CLOSE)))
}
/** Open or close the list of a tab on a phone. The middle of the free part of the map stays in its middle. */
function unfold(open) {
  const before = { ...room }
  document.body.classList.toggle('open', open)
  measure()
  if (!phone.matches) return
  view.x += (room.right - before.right) / 2 / view.scale
  view.y += (room.bottom - before.bottom) / 2 / view.scale
}
function closeLists() {
  unfold(false)
  $('query').blur()
  $('results').hidden = true
}
function hide(bare = !document.body.classList.contains('bare')) {
  document.body.classList.toggle('bare', bare)
  measure()
}
const route = () => current.points.length ? fit([start, ...current.points.map(p => p.n)], 900) : centred({ x: 0, y: 0 }, .13)

/** Let the user choose whether the plan keeps an order. */
function orderSwitch() {
  $('ordered').addEventListener('change', e => {
    set({ ordered: e.target.checked })
    $('stage').hidden = true
    const fresh = orderLost ? '原来的顺序没有保存，已按离起点的远近重新排列' : '开始记录加点顺序'
    say(e.target.checked ? fresh : '不再记录顺序，导出的网页只显示点了哪些天赋')
    changed()
    measure()
  })
}

// ---- pointer
const fingers = new Map()
function drag(e) {
  const before = fingers.get(e.pointerId), other = [...fingers.values()].find(f => f.pointerId !== e.pointerId)
  if (other) {
    const span = f => Math.hypot(f.clientX - other.clientX, f.clientY - other.clientY)
    zoom(span(e) / Math.max(1, span(before)), other.clientX, other.clientY)
  } else {
    view.x -= (e.clientX - before.clientX) / view.scale
    view.y -= (e.clientY - before.clientY) / view.scale
    redraw()
  }
  mode.moved += Math.hypot(e.clientX - before.clientX, e.clientY - before.clientY)
  fingers.set(e.pointerId, e)
}
function release(e) {
  if (!fingers.delete(e.pointerId)) return
  canvas.classList.toggle('moving', fingers.size > 0)
  if (e.type === 'pointerup' && mode.moved < 6) click(nearest(e), e.pointerType !== 'mouse')
}
function pointer() {
  canvas.addEventListener('pointerdown', e => {
    if (e.button) return // only the left button moves the map and takes points
    if (!fingers.size) mode.moved = 0
    fingers.set(e.pointerId, e)
    canvas.setPointerCapture(e.pointerId)
    canvas.classList.add('moving')
    $('stage').hidden = true
    if (phone.matches) unfold(false)
  })
  canvas.addEventListener('pointermove', e => {
    if (fingers.has(e.pointerId)) drag(e)
    else if (e.pointerType === 'mouse') hover(nearest(e))
  })
  canvas.addEventListener('pointerup', release)
  canvas.addEventListener('pointercancel', release)
  canvas.addEventListener('pointerleave', () => { if (!fingers.size) hover(null) })
  canvas.addEventListener('wheel', e => { e.preventDefault(); zoom(Math.exp(-e.deltaY * .0016), e.clientX, e.clientY) }, { passive: false })
}

// ---- keys
const MOVES = { ArrowLeft: [-80, 0], ArrowRight: [80, 0], ArrowUp: [0, -80], ArrowDown: [0, 80] }
const KEYS = {
  h: () => hide(), '/': () => $('query').focus(), '+': () => zoom(1.4), '=': () => zoom(1.4), '-': () => zoom(1 / 1.4),
  Escape: () => { openChoice(null); pin(null); $('stage').hidden = true },
}
function move([x, y]) {
  view.x += x / view.scale
  view.y += y / view.scale
  redraw()
}
/** Return what a key does, or nothing. */
function meaning(e) {
  const held = e.ctrlKey || e.metaKey
  if (held && mode.editing && e.key.toLowerCase() === 'z') return () => again(e.shiftKey ? redo : undo)
  if (held || e.altKey) return null
  return e.target === canvas && MOVES[e.key] ? () => move(MOVES[e.key]) : KEYS[e.key]
}
function leaveField(field) {
  field.blur()
  if (field !== $('query')) return
  field.value = ''
  find('')
}
function onKey(e) {
  const writing = e.target.matches('input:not([type=range], [type=checkbox])'), run = writing ? null : meaning(e)
  if (writing && e.key === 'Escape') leaveField(e.target)
  if (!run) return
  e.preventDefault()
  run()
}
function again(run) {
  run()
  openChoice(null)
  changed()
}

// ---- buttons
function lists() {
  for (const id of ['sheet', 'results']) {
    $(id).addEventListener('click', e => { const row = e.target.closest('.step'); if (row) follow(row) })
    $(id).addEventListener('mouseover', e => { look.marked = byId.get(Number(e.target.closest('.step')?.dataset.id)) ?? null; redraw() })
    $(id).addEventListener('mouseleave', () => { look.marked = null; redraw() })
  }
  document.querySelector('.tabs').addEventListener('click', e => {
    if (!e.target.dataset.tab) return
    const shown = mode.tab === e.target.dataset.tab && document.body.classList.contains('open')
    mode.tab = e.target.dataset.tab
    unfold(!shown)
    document.querySelectorAll('.tabs button').forEach(b => b.setAttribute('aria-selected', b === e.target))
    render()
    $('sheet').scrollTop = 0
    if (mode.tab === 'ascendancy' && !current.ascendancy.length) travel(centred(ascendancyStart, Math.max(view.scale, CLOSE)))
  })
}
function tools() {
  press('back', () => stride(-1))
  press('ahead', () => stride(1))
  press('closer', KEYS['+'])
  press('farther', KEYS['-'])
  press('route', () => travel(route()))
  press('whole', () => travel(fit(nodes, 1200)))
  press('labels', () => { look.names = !look.names; $('labels').setAttribute('aria-pressed', look.names); redraw() })
  press('hide', () => { hide(true); say('按 H 键或点右上角，界面就回来') })
  press('reveal', () => hide(false))
  $('query').addEventListener('input', e => { pin(null); find(e.target.value) })
  $('query').addEventListener('focus', e => find(e.target.value))
  $('search').addEventListener('submit', e => { e.preventDefault(); if (look.matches.size) travel(fit([...look.matches], 1500)) })
  document.addEventListener('pointerdown', e => { if (!e.target.closest('#search')) $('results').hidden = true })
}
function editor() {
  press('edit', () => {
    mode.editing = !mode.editing
    openChoice(null)
    pin(null)
    render()
    if (!mode.editing && mode.unsaved) say('修改还没有保存，点「导出网页」得到新的文件')
  })
  press('undo', () => again(undo))
  press('redo', () => again(redo))
  press('clear', () => { again(clear); say('已清空，按撤销可以找回') })
  press('save', save)
  press('leave', () => { history.replaceState(null, '', `#${plan.draft}!`); location.reload() })
  $('choice').addEventListener('click', e => { const button = e.target.closest('[data-pick]'); if (button) pick(button.dataset.pick) })
  $('sheet').addEventListener('click', e => {
    const all = e.target.closest('[data-all]')?.dataset.all
    if (all === undefined) return
    chooseAll(all ? Number(all) : null)
    changed()
  })
  $('title').addEventListener('change', e => { set({ title: e.target.value.trim() || plan.title }); changed() })
  $('title').addEventListener('keydown', e => { if (e.key === 'Enter') e.target.blur() })
}

/** Learn how much of the map the panels cover. */
function measure() {
  const side = id => document.querySelector(id).getBoundingClientRect(), none = { left: 0, right: 0, top: 0, bottom: 0 }
  const under = id => side(id).height ? innerHeight - side(id).top : 0
  const desk = () => ({ ...none, left: side('.panel').right, right: 70, bottom: under('.bar') })
  const beside = () => side('.panel').top < STRIP // the list stands at the right of a phone that lies down
  const hand = () => ({ ...none, top: STRIP, ...beside() ? { right: side('.panel').width } : { bottom: Math.max(under('.bar'), under('.panel')) } })
  const covered = phone.matches ? hand : desk
  Object.assign(room, document.body.classList.contains('bare') ? none : covered())
  document.documentElement.style.setProperty('--low', `${room.bottom}px`)
  resize()
}
async function begin() {
  $('who').textContent = [tree.className, tree.ascendancy].filter(Boolean).join('　')
  $('leave').hidden = !plan.draft
  $('ascendancyTab').hidden = !ascendancyStart
  for (const part of [lists, tools, editor, orderSwitch, pointer]) part()
  stageForm({ editing: () => mode.editing, go, changed })
  $('slider').addEventListener('input', e => go(Number(e.target.value)))
  addEventListener('keydown', onKey)
  addEventListener('beforeunload', e => { if (mode.unsaved) e.preventDefault() })
  render()
  await loadArt()
  Object.assign(look, { ready: true, drawn: placeBoxes })
  const gem = document.createElement('canvas') // the handle of the slider is the gem in the middle of an ascendancy
  document.body.append(gem)
  gem.style.width = '34px'
  drawIcon(gem, { kind: 'ascendancyStart' })
  document.documentElement.style.setProperty('--gem', `url(${gem.toDataURL()})`)
  gem.remove()
  drawIcons()
  measure()
  Object.assign(view, route())
  new ResizeObserver(() => { measure(); drawBar() }).observe(canvas)
  new ResizeObserver(drawBar).observe($('rail'))
  document.body.classList.add('ready')
}
begin()
