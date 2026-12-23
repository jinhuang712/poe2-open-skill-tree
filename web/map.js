// Draws the tree with the art of the game. One map unit is one unit of the game.
import { art, ascended, byId, chosen, current, nodes, starts, takenAt, tree, visible } from './tree.js'

export const canvas = document.getElementById('map')
const ctx = canvas.getContext('2d')
export const SIZE = { // half the width of the icon and of the frame
  small: [37, 54], notable: [54, 80], keystone: [82, 120], socket: [0, 76], start: [0, 0],
  ascendancySmall: [37, 80], ascendancyNotable: [54, 100], ascendancyStart: [0, 50],
}
const states = kind => ['unalloc', 'path', 'alloc'].map(s => `${kind}-${s}`)
const FRAME = Object.fromEntries(['small', 'notable', 'keystone', 'socket', 'ascendancyStart'].map(kind => [kind, states(kind)]))
const GLOW = 380, PORTRAIT = 1500, RING = 2000, FAINT = .15
const SKY = '#040810', CREAM = '#ece2c6', FOUND = '#ff5b3a', GOLD = '#ffe2a0', LOSS = '#e2452c'
const LEAST = { small: 4, notable: 8.5, keystone: 11, socket: 8 } // pixels: a taken passive stays this large from far away
export const view = { x: 0, y: 0, scale: .1 } // x, y: the unit in the middle; scale: pixels for one unit
const images = {}, atlases = {}, SIZES = 4 // atlases: the icons as they are and dark, each in some sizes
/** What the map shows beside the points: the passive under the pointer, the one that the panel points at, the passives that a click
 * would take or give back, and the hits of the search. drawn is called after each picture. */
export const look = {
  hovered: null, marked: null, pinned: null, preview: [], loss: [], matches: new Set(), names: false, ready: false, waiting: false, drawn: () => {},
}

// ---- art
/** Unpack the images that the page holds. */
export async function loadArt() {
  await Promise.all(Object.entries(art.images).map(async ([name, url]) => {
    const image = new Image()
    image.src = url
    await image.decode()
    images[name] = await createImageBitmap(image)
  }))
  for (const name of ['tree', 'ascendancy']) {
    if (images[name]) Object.assign(atlases, { [name]: { lit: shrink(images[name]), dark: shrink(darken(images[name])) } })
  }
}
/** Return an image with copies at a half, a quarter and an eighth of its size. Safari needs 300 ms to make every icon small from the whole image. */
function shrink(image) {
  const sizes = [image]
  while (sizes.length < SIZES) {
    const last = sizes.at(-1), copy = Object.assign(document.createElement('canvas'), { width: Math.ceil(last.width / 2), height: Math.ceil(last.height / 2) })
    const c = copy.getContext('2d')
    c.imageSmoothingQuality = 'high'
    c.drawImage(last, 0, 0, last.width / 2, last.height / 2)
    sizes.push(copy)
  }
  return sizes
}
function darken(image) {
  const copy = Object.assign(document.createElement('canvas'), { width: image.width, height: image.height }), c = copy.getContext('2d')
  c.drawImage(image, 0, 0)
  c.globalCompositeOperation = 'source-atop'
  c.fillStyle = 'rgba(0, 0, 0, .5)'
  c.fillRect(0, 0, copy.width, copy.height)
  return copy
}
/** Turn the colours across a line into strokes that lie on each other, the widest first. */
function strokes(kind) {
  const rows = art.lines[kind], half = (rows.length - 1) / 2, out = []
  let below = 0
  for (let k = 0; k <= half; k++) {
    const colour = rows[k].map((v, c) => (v + rows[rows.length - 1 - k][c]) / 2), alpha = colour[3] / 255
    if (alpha < .02) continue
    const own = alpha >= .99 ? 1 : Math.max(0, 1 - (1 - alpha) / (1 - below))
    below = Math.max(below, alpha >= .99 ? 0 : alpha)
    out.push([rows.length - 2 * k, `rgba(${colour.slice(0, 3).map(Math.round)}, ${own.toFixed(3)})`])
  }
  return out
}
const LINE = Object.fromEntries(Object.keys(art.lines).map(kind => [kind, strokes(kind)]))
const lines = tree.lines.filter(l => l[2]).map(([a, b, kind, x, y, radius, from, to]) => {
  const p = byId.get(a), q = byId.get(b), path = new Path2D()
  if (radius) path.arc(x, y, radius, from, to)
  else { path.moveTo(p.x, p.y); path.lineTo(q.x, q.y) }
  return { p, q, kind, path }
})
const fromStart = lines.filter(l => l.p.kind === 'start' || l.q.kind === 'start'), others = lines.filter(l => !fromStart.includes(l))

// ---- draw
/** Draw the map again with the next picture of the screen. */
export function redraw() {
  if (look.waiting || !look.ready) return
  look.waiting = true
  requestAnimationFrame(() => { look.waiting = false; draw(); look.drawn() })
}
function sprite(sheet, place, x, y, half) {
  if (place) ctx.drawImage(sheet, place[0], place[1], place[2], place[3], x - half, y - half, half * 2, half * 2)
}
function piece(name, x, y, half, dark) { // an icon or a frame, from the sheet that holds it
  const sheet = art.tree[name] ? 'tree' : 'ascendancy', place = art[sheet][name]
  if (!place) return
  const smaller = Math.log2(place[2] / (half * 2 * view.scale * devicePixelRatio)), k = Math.max(0, Math.min(SIZES - 1, Math.floor(smaller)))
  sprite(atlases[sheet][dark ? 'dark' : 'lit'][k], place.map(v => v / 2 ** k), x, y, half)
}
/** Return the icon of a passive. A choice brings its own icon. */
function iconOf(n) {
  const option = chosen(n)
  return option?.icon >= 0 ? tree.icons[option.icon] : n.icon
}
/** Return the frame of a passive. step is 0 when it is not taken, 1 on the way to the pointer, and 2 when it is taken. */
const frameOf = (n, step) => (n.frame ?? FRAME[n.kind])?.[step]
/** Draw a passive as it is on the tree into a small canvas, for the panel. */
export function drawIcon(small, n) {
  const side = small.clientWidth * devicePixelRatio, half = side / 2, c = small.getContext('2d'), [inner, outer] = SIZE[n.kind]
  const place = (name, size) => {
    const sheet = art.tree[name] ? 'tree' : 'ascendancy', from = art[sheet][name]
    if (from) c.drawImage(images[sheet], ...from, half - half * size, half - half * size, side * size, side * size)
  }
  Object.assign(small, { width: side, height: side })
  c.imageSmoothingQuality = 'high'
  place(iconOf(n), inner / outer)
  place(frameOf(n, 2), 1)
}
function drawMiddle() {
  sprite(images.portrait, [0, 0, images.portrait.width, images.portrait.height], 0, 0, PORTRAIT)
  for (const n of starts()) {
    ctx.save()
    ctx.rotate(Math.PI / 2 + Math.atan2(n.y, n.x))
    sprite(images.marker, [0, 0, 2000, 2000], 0, 0, RING)
    ctx.restore()
  }
  sprite(images.ring, [0, 0, 2000, 2000], 0, 0, RING)
}
function drawGlows(taken, seen) {
  const pattern = (name, x, y) => seen(x, y) && sprite(images.glow, art.glow[name], x, y, GLOW)
  ctx.globalAlpha = FAINT
  for (const [x, y, k] of tree.glows) pattern(tree.patterns[k], x, y)
  for (const n of nodes) if (n.glow && !taken.has(n)) pattern(n.glow, n.x, n.y)
  ctx.globalAlpha = 1
  for (const n of nodes) if (n.glow && taken.has(n)) pattern(n.glow, n.x, n.y)
}
/** Return which picture of the game a line has: taken, on the way to the pointer, or neither. */
function stateOf({ p, q }, taken, ahead) {
  const both = rule => rule(p) && rule(q)
  if (both(n => taken.has(n))) return 'intermediateactive'
  return both(n => taken.has(n) || ahead.has(n)) ? 'intermediate' : 'normal'
}
/** Join the lines that look alike into one path, because a stroke for each line is slow. */
function joinAlike(list, taken) {
  const paths = new Map(), ahead = new Set(look.preview)
  for (const line of list.filter(l => visible(l.p) && visible(l.q))) {
    const kind = `${line.kind}-${stateOf(line, taken, ahead)}`
    if (!paths.has(kind)) paths.set(kind, new Path2D())
    paths.get(kind).addPath(line.path)
  }
  return [...paths]
}
function strokeLines(path, layers, least) { // least: pixels, so that a line stays visible from far away
  const wider = Math.max(1, least / view.scale / layers[0][0])
  for (const [width, colour] of layers) {
    ctx.lineWidth = width * wider
    ctx.strokeStyle = colour
    ctx.stroke(path)
  }
}
function drawLines(list, taken) {
  const paths = joinAlike(list, taken), far = view.scale < .22 // then the edges of a line cannot be seen
  for (const [kind, path] of paths.filter(([k]) => k.endsWith('normal'))) strokeLines(path, far ? [[LINE[kind][0][0], 'rgb(52, 45, 30)']] : LINE[kind], 1)
  for (const [kind, path] of paths.filter(([k]) => !k.endsWith('normal'))) strokeLines(path, LINE[kind], 3.4)
}
/** Draw icons first and frames after them, because a change of the sheet for every passive is slow. */
function drawNodes(list, taken) {
  const lit = n => taken.has(n) || n === look.hovered, ahead = new Set(look.preview)
  const grown = new Map(list.map(n => [n, lit(n) ? growth(n) : 1]))
  ctx.imageSmoothingQuality = 'low' // the copies of shrink() have nearly the right size
  for (const n of list.filter(m => !lit(m))) piece(n.icon, n.x, n.y, SIZE[n.kind][0], true)
  for (const n of list.filter(lit)) piece(iconOf(n), n.x, n.y, SIZE[n.kind][0] * grown.get(n), false)
  for (const n of list) piece(frameOf(n, lit(n) ? 2 : Number(ahead.has(n))), n.x, n.y, SIZE[n.kind][1] * grown.get(n), false)
}
/** Return how much larger a lit passive is drawn, so that the route can be read from far away. */
const growth = n => Math.max(n === look.hovered ? 1.12 : 1, (LEAST[n.kind] ?? 0) / view.scale / (SIZE[n.kind][1] || 1))
function drawRing(n, colour, width, gap) {
  ctx.strokeStyle = colour
  ctx.lineWidth = width / view.scale
  ctx.beginPath()
  ctx.arc(n.x, n.y, SIZE[n.kind][1] * growth(n) + gap / view.scale, 0, Math.PI * 2)
  ctx.stroke()
}
/** Show what the pointer is about to do: the passive under it, and the points that a click gives back. */
function drawPointer(taken) {
  const loss = new Set(look.loss)
  ctx.lineWidth = Math.max(16, 3 / view.scale)
  ctx.strokeStyle = LOSS
  const going = ({ p, q }) => (loss.has(p) || loss.has(q)) && taken.has(p) && taken.has(q)
  if (loss.size) for (const line of lines.filter(going)) ctx.stroke(line.path)
  for (const n of loss) drawRing(n, LOSS, 2.5, 1)
  for (const n of new Set([look.marked, look.pinned])) if (n) drawRing(n, GOLD, 3, 6)
  if (look.hovered) drawRing(look.hovered, look.loss.length ? LOSS : GOLD, 2, 3)
}
function drawFound(seen) {
  ctx.strokeStyle = FOUND
  ctx.lineWidth = Math.max(14, 2.5 / view.scale)
  for (const n of look.matches) {
    if (!seen(n.x, n.y) || !visible(n)) continue
    ctx.beginPath()
    ctx.arc(n.x, n.y, SIZE[n.kind][1] * 1.25 + 3 / view.scale, 0, Math.PI * 2)
    ctx.stroke()
  }
}
function drawNames(taken) {
  const size = Math.max(13 / view.scale, 34)
  ctx.font = `600 ${size}px "PingFang SC", "Microsoft YaHei", "Noto Sans SC", sans-serif`
  ctx.textAlign = 'center'
  ctx.lineJoin = 'round'
  ctx.lineWidth = size * .28
  ctx.strokeStyle = SKY
  ctx.fillStyle = CREAM
  const boxes = []
  for (const n of [...taken].filter(m => /otable|keystone/.test(m.kind)).toSorted((a, b) => a.y - b.y)) {
    const width = ctx.measureText(n.name).width, r = SIZE[n.kind][1]
    const spots = [[n.x, n.y - r - size * .4], [n.x, n.y + r + size * 1.1], [n.x + r + width / 2 + size * .3, n.y + size * .35], [n.x - r - width / 2 - size * .3, n.y + size * .35]]
    const box = ([x, y]) => [x - width / 2, y - size, x + width / 2, y + size * .25]
    const clash = spot => boxes.filter(b => box(spot)[2] > b[0] && box(spot)[0] < b[2] && box(spot)[3] > b[1] && box(spot)[1] < b[3]).length
    const best = spots.reduce((a, b) => clash(b) < clash(a) ? b : a)
    boxes.push(box(best))
    ctx.strokeText(n.name, ...best)
    ctx.fillText(n.name, ...best)
  }
}
const takenNow = () => new Set([...takenAt(current.count), ...ascended()])
function draw() {
  const { width, height } = canvas, ratio = devicePixelRatio, zoomed = view.scale * ratio
  const reach = [width / zoomed / 2 + GLOW, height / zoomed / 2 + GLOW]
  const seen = (x, y) => Math.abs(x - view.x) < reach[0] && Math.abs(y - view.y) < reach[1]
  const taken = takenNow()
  ctx.setTransform(1, 0, 0, 1, 0, 0)
  ctx.fillStyle = SKY
  ctx.fillRect(0, 0, width, height)
  ctx.setTransform(zoomed, 0, 0, zoomed, width / 2 - view.x * zoomed, height / 2 - view.y * zoomed)
  ctx.imageSmoothingQuality = 'medium'
  drawLines(fromStart, taken)
  drawMiddle()
  drawGlows(taken, seen)
  drawLines(others, taken)
  drawNodes(nodes.filter(n => seen(n.x, n.y) && visible(n)), taken)
  drawFound(seen)
  drawPointer(taken)
  if (look.names) drawNames(taken)
}

// ---- view
const clamp = scale => Math.min(1.6, Math.max(.012, scale))
/** The part of the map that the panels leave free, in pixels from each side. The page sets it. */
export const room = { left: 0, right: 0, top: 0, bottom: 0 }
/** Return the view that puts a place in the middle of the free part of the map. */
export function centred({ x, y }, scale) {
  return { x: x - (room.left - room.right) / 2 / scale, y: y - (room.top - room.bottom) / 2 / scale, scale }
}
/** Return the view that shows a list of passives. */
export function fit(list, margin) {
  const xs = list.map(n => n.x), ys = list.map(n => n.y), box = canvas.getBoundingClientRect()
  const [left, right, top, bottom] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)]
  const width = box.width - room.left - room.right, height = box.height - room.top - room.bottom
  return centred({ x: (left + right) / 2, y: (top + bottom) / 2 }, clamp(Math.min(width / (right - left + margin), height / (bottom - top + margin))))
}
/** Change the scale, and keep the place under the pointer. */
export function zoom(factor, sx, sy) {
  const box = canvas.getBoundingClientRect(), scale = clamp(view.scale * factor)
  const dx = sx === undefined ? (room.left - room.right) / 2 : sx - box.left - box.width / 2
  const dy = sy === undefined ? (room.top - room.bottom) / 2 : sy - box.top - box.height / 2
  Object.assign(view, { x: view.x + dx / view.scale - dx / scale, y: view.y + dy / view.scale - dy / scale, scale })
  redraw()
}
/** Move to a view. */
export function travel(to) {
  const from = { ...view }, began = performance.now(), calm = matchMedia('(prefers-reduced-motion: reduce)').matches
  const frame = now => {
    const t = calm ? 1 : Math.min(1, Math.max(0, now - began) / 350), eased = 1 - (1 - t) ** 3
    view.x = from.x + (to.x - from.x) * eased
    view.y = from.y + (to.y - from.y) * eased
    view.scale = from.scale * (to.scale / from.scale) ** eased
    redraw()
    if (t < 1) requestAnimationFrame(frame)
  }
  requestAnimationFrame(frame)
}
/** Follow the size of the window. */
export function resize() {
  const box = canvas.getBoundingClientRect()
  Object.assign(canvas, { width: Math.round(box.width * devicePixelRatio), height: Math.round(box.height * devicePixelRatio) })
  redraw()
}
/** Return the passive under the pointer, or null. */
export function nearest(e) {
  const box = canvas.getBoundingClientRect()
  const x = view.x + (e.clientX - box.left - box.width / 2) / view.scale, y = view.y + (e.clientY - box.top - box.height / 2) / view.scale
  let best = null, reach = Infinity
  for (const n of nodes) {
    const d = Math.hypot(n.x - x, n.y - y), size = Math.max(SIZE[n.kind][1], (e.pointerType === 'mouse' ? 9 : 20) / view.scale)
    if (n.kind !== 'start' && n.kind !== 'ascendancyStart' && d < size && d < reach && visible(n)) [best, reach] = [n, d]
  }
  return best
}
