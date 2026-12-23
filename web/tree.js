// The passives, and the points that are taken. This file knows nothing about drawing.
const source = document.documentElement.outerHTML // the page before any change, for the export
const read = id => JSON.parse(document.getElementById(id).textContent)
export const tree = read('tree')
export const plan = read('plan')
export const art = read('art')
const ALL_QUESTS = 65 // the level at which the story and its points are done
const FIRST_LEVEL = 23 // a character has this many points more than its level: one for each level after the first, and 24 from quests

export const nodes = tree.nodes.map(([id, x, y, kind, icon, frame, name, effects, glow]) => ({
  id, x, y, kind: tree.kinds[kind], icon: tree.icons[icon], frame: tree.frames[frame], name: tree.names[name],
  lines: tree.effects[effects], glow: tree.patterns[glow], near: new Set(),
  ascendancy: tree.kinds[kind].startsWith('ascendancy'), free: false, gate: null, any: effects === tree.attribute.effects,
}))
export const byId = new Map(nodes.map(n => [n.id, n]))
for (const [a, b] of tree.lines) { byId.get(a).near.add(byId.get(b)); byId.get(b).near.add(byId.get(a)) }
for (const id of tree.free) byId.get(id).free = true
for (const [gate, ids] of Object.entries(tree.gates)) for (const id of ids) byId.get(id).gate = Number(gate)

export const start = byId.get(tree.start)
export const ascendancyStart = byId.get(tree.ascendancyStart)
const has = (list, id) => list.some(n => n.id === id)
const sum = list => list.reduce((a, b) => a + b, 0)

/** The points now. count of them are taken, in the order of play. The lists are never changed in place, so that undo can keep the old ones. */
export const current = {
  title: plan.title, ordered: plan.ordered, stages: plan.stages, choices: plan.choices, count: plan.points.length,
  points: plan.points.map(([id, group, mark]) => ({ n: byId.get(id), group, goal: mark % 2 > 0, core: mark > 1 })).filter(p => p.n),
  ascendancy: plan.ascendancy.map(id => byId.get(id)),
}
const past = [], future = []

/** Return the choices that a passive offers. Those of a passive with any attribute can stay open. */
export const options = n => n.any ? tree.attribute.choices : tree.choices[n.id] ?? []
/** Return the choice that is made at a passive. */
export const chosen = n => options(n)[current.choices[n.id]]
/** Return the name and the effects that a passive has now. A chosen attribute takes the place of any attribute. */
export const seen = n => n.any ? chosen(n) ?? n : n
/** Return the points that a list of passives costs. */
export const spent = list => list.filter(n => !n.free).length
/** Return what a point of the ascendancy opens. A point with choices has one entry for each, and opens nothing before one is made. */
const gift = (n, s, list = tree.opens[n.id] ?? []) => list.length > 1 ? list[s.choices[n.id]] : list[0]
/** Return the starts that the points of the ascendancy open, with the start of the class. */
export const starts = (s = current) => [start, ...s.ascendancy.map(n => byId.get(gift(n, s)?.start)).filter(Boolean)]
/** Return the points that the ascendancy gives for the tree. */
export const bonus = (s = current) => sum(s.ascendancy.map(n => gift(n, s)?.bonus ?? 0))
/** Return the points that a stage can use. */
export const budget = stage => stage.budget + bonus()
/** Return the passives that are taken after a number of points, with the starts. */
export const takenAt = value => new Set([...starts(), ...current.points.slice(0, value).map(p => p.n)])
/** Return the passives of the ascendancy that are taken, with its start. */
export const ascended = (s = current) => new Set(ascendancyStart ? [ascendancyStart, ...s.ascendancy] : [])
/** Return the passives of the side that a passive belongs to: the tree or the ascendancy. */
export const around = n => n.ascendancy ? ascended() : takenAt(current.count)

/** Tell whether a passive shows up. Some appear only after a choice or a point of the ascendancy. */
export function visible(n, s = current) {
  if (n.kind === 'start') return starts(s).includes(n)
  if (n.gate) return has(s.ascendancy, n.gate)
  const rule = tree.when[n.id]
  return !rule || (s.choices[rule[0]] ?? -1) === rule[1]
}

const extra = n => n.free ? 0 : 1
/** Return the cheapest way from the taken passives to every other passive, or only as far as a goal. */
export function reach(taken, goal = null, s = current) {
  const best = new Map([...taken].map(n => [n, { cost: 0, from: null }])), queue = [...taken]
  for (let k = 0; k < queue.length && queue[k] !== goal; k++) {
    const from = queue[k], { cost } = best.get(from)
    const nearer = n => visible(n, s) && !(best.get(n)?.cost <= cost + extra(n))
    for (const next of [...from.near].filter(nearer)) {
      best.set(next, { cost: cost + extra(next), from })
      queue.splice(next.free ? k + 1 : queue.length, 0, next)
    }
  }
  return best
}

/** Return the passives on the cheapest way to a goal, or null. */
export function way(taken, goal, s = current) {
  const best = reach(taken, goal, s), path = []
  if (!best.has(goal)) return null
  for (let n = goal; best.get(n).from; n = best.get(n).from) path.unshift(n)
  return path
}

/** Return the passives of a list that still reach one of the first passives. */
function joined(first, list, s) {
  const wanted = new Set(list.filter(n => visible(n, s))), found = new Set(first), queue = [...first]
  while (queue.length) for (const next of queue.pop().near) if (wanted.has(next) && !found.has(next)) { found.add(next); queue.push(next) }
  return list.filter(n => found.has(n))
}

/** Return the shortest way from the passives that are done to a wanted one, only through the passives of a set. */
function wayInside(done, inside, wanted) {
  const from = new Map(), queue = [...done]
  for (const n of queue) {
    for (const next of n.near) {
      if (done.has(next) || from.has(next) || !inside.has(next)) continue
      from.set(next, n)
      if (!wanted(next)) { queue.push(next); continue }
      const path = [next]
      while (from.has(path[0])) path.unshift(from.get(path[0]))
      return path.slice(1)
    }
  }
  return []
}

/** Return a state whose points can be taken in their order. A point that joins others to the start moves before the first of them. */
function playable(s) {
  const stageAt = k => { const found = s.stages.findIndex(x => k < x.end); return found < 0 ? s.stages.length - 1 : found }
  const rows = new Map(s.points.map((p, k) => [p.n, { p, stage: stageAt(k), taken: k < s.count }]))
  const done = new Set(starts(s)), inside = new Set(rows.keys()), out = []
  for (const [n, { stage, taken }] of rows) {
    if (done.has(n)) continue
    const near = [...n.near].some(m => done.has(m)), path = near ? [n] : wayInside(done, inside, m => m === n)
    for (const m of path) { out.push({ p: rows.get(m).p, stage, taken }); done.add(m) }
  }
  return {
    ...s, points: out.map(row => row.p), count: out.filter(row => row.taken).length,
    stages: s.stages.map((x, k) => endingAt(x, out.filter(row => row.stage <= k).length)),
  }
}

/** Return points without a known order in one that starts at the class: always the nearest large passive next. */
function nearestFirst(points) {
  const rows = new Map(points.map(p => [p.n, p])), done = new Set(starts()), inside = new Set(rows.keys()), out = []
  const take = path => path.forEach(n => { done.add(n); out.push(rows.get(n)) })
  for (const wanted of [n => /notable|keystone|socket/.test(n.kind), () => true]) {
    for (let path = wayInside(done, inside, wanted); path.length; path = wayInside(done, inside, wanted)) take(path)
  }
  return out
}

/** Return a stage that ends at another point. */
function endingAt(stage, end) { return { ...stage, end } }

/** Return a state without the points that nothing connects any more. */
function tidy(s) {
  const ready = n => (tree.needs[n.id] ?? []).every(id => has(s.ascendancy, id))
  const ascendancy = joined(ascended({ ascendancy: [] }), s.ascendancy.filter(ready), s)
  if (ascendancy.length < s.ascendancy.length) return tidy({ ...s, ascendancy })
  const kept = new Set(joined(starts(s), s.points.map(p => p.n), s))
  const left = value => s.points.slice(0, value).filter(p => kept.has(p.n)).length
  return playable({
    ...s, points: s.points.filter(p => kept.has(p.n)), stages: s.stages.map(x => endingAt(x, left(x.end))), count: left(s.count),
    choices: Object.fromEntries(Object.entries(s.choices).filter(([id]) => has(ascendancy, Number(id)) || kept.has(byId.get(Number(id))))),
  })
}
if (plan.draft) Object.assign(current, tidy(current)) // the ascendancy may have changed, and with it the passives that can be reached

function change(next) {
  past.push({ ...current })
  future.length = 0
  Object.assign(current, next)
}

/** Return the state without one passive and everything that only it connects. */
function without(n) {
  if (n.ascendancy) return tidy({ ...current, ascendancy: current.ascendancy.filter(m => m !== n) })
  const left = value => value - Number(current.points.slice(0, value).some(p => p.n === n))
  return tidy({
    ...current, points: current.points.filter(p => p.n !== n), count: left(current.count), stages: current.stages.map(s => endingAt(s, left(s.end))),
  })
}

/** Return the passives that go when one is given back. */
export function lossOf(n) {
  const next = without(n), kept = new Set([...next.ascendancy, ...next.points.map(p => p.n)])
  return [...current.ascendancy, ...current.points.map(p => p.n)].filter(m => !kept.has(m))
}

/** Give a passive back, with everything that only it connects. */
export function remove(n) { change(without(n)) }

/** Take a passive and the way to it. Return a message when that is not possible. */
export function add(n) { return n.ascendancy ? addInner(n) : addPoint(n) }

function addInner(n) {
  const rivals = tree.either.find(group => group.includes(n.id)) ?? [] // only one of these can be taken
  const base = tidy({ ...current, ascendancy: current.ascendancy.filter(m => !rivals.includes(m.id)) })
  const missing = (tree.needs[n.id] ?? []).filter(id => !has(base.ascendancy, id)).map(id => byId.get(id).name)
  if (missing.length) return `先点${missing.join('、')}`
  const path = way(ascended(base), n, base), ascendancy = [...base.ascendancy, ...path ?? []]
  if (!path) return '点不到这里'
  if (spent(ascendancy) > tree.limit) return `升华只有 ${tree.limit} 点`
  return void change({ ...base, ascendancy })
}

function addPoint(n) {
  const { count, points, stages } = current, path = way(takenAt(count), n)
  if (!path) return '点不到这里'
  const old = new Map(points.map(p => [p.n, p])), fresh = new Set(path)
  const added = path.map(m => ({ core: false, group: '', ...old.get(m), n: m, goal: m === n || Boolean(old.get(m)?.goal) }))
  const others = list => list.filter(p => !fresh.has(p.n)), total = count + path.length
  const before = (s, k) => s.end < count || (s.end === count && s.end >= budget(s) && k < stages.length - 1) // a full stage stays as it is
  change({
    points: [...points.slice(0, count), ...added, ...others(points.slice(count))], count: total,
    stages: stages.map((s, k) => before(s, k) ? s : endingAt(s, total + others(points.slice(count, s.end)).length)),
  })
}

/** Return choices with another one at some passives, or without one for null. */
function chosenAt(list, k) {
  const { ...choices } = current.choices
  for (const n of list) if (k === null) delete choices[n.id]; else choices[n.id] = k
  return choices
}
/** Make a choice at a passive, and give back the points that need another choice. */
export function choose(n, k) { change(tidy({ ...current, choices: chosenAt([n], k) })) }
/** Return the taken passives with any attribute, up to the slider: those that are still open, or those with a choice. */
export const attributes = open => current.points.slice(0, current.count).map(p => p.n).filter(n => n.any && open === !chosen(n))
/** Choose an attribute for all of these that are still open, or give all of these choices back for null. */
export function chooseAll(k) { change({ ...current, choices: chosenAt(attributes(k !== null), k) }) }

/** Give every point back. */
export function clear() {
  change({ points: [], ascendancy: [], choices: {}, count: 0, stages: current.stages.slice(-1).map(s => endingAt(s, 0)) })
}

/** Return the level at which a character has a number of points. */
export const levelOf = points => points - FIRST_LEVEL
/** Tell whether a number of points names a level. Before that, a character still lacks some points from quests. */
export const levelled = points => levelOf(points) >= ALL_QUESTS
const nameOf = points => levelled(points) ? `${levelOf(points)} 级` : `前 ${points} 点`

/** End a stage at the points that are taken now. Return a message when that is not possible. */
export function split() {
  const { count, stages } = current, k = stages.findIndex(s => s.end >= count)
  if (!count || stages[k].end === count) return '把滑块拖到两个阶段之间，再分段'
  return void change({ stages: [...stages.slice(0, k), { name: nameOf(count - bonus()), budget: count - bonus(), end: count }, ...stages.slice(k)] })
}

/** Change the name or the level of a stage. A name that follows from the level changes with it, and a name such as 60 级 sets the level. */
export function editStage(k, { name, level: given }) {
  const typed = name?.match(/^\s*(\d{1,3})\s*级?\s*$/), level = typed ? Number(typed[1]) : given
  if (typed) name = ''
  const old = current.stages[k], points = level ? Math.min(100, Math.max(1, level)) + FIRST_LEVEL : old.budget
  const fitting = typed || old.name === nameOf(old.budget) ? `${levelOf(points)} 级` : old.name
  change({ stages: current.stages.with(k, { ...old, name: name?.trim() || fitting, budget: points }) })
}

/** Join a stage with the next one. */
export function dropStage(k) { change({ stages: current.stages.toSpliced(k, 1) }) }

/** Tell whether the page came without the order of its points. A draft always keeps the order. */
export const orderLost = !plan.ordered && !plan.draft
/** Change a setting of the plan: its title, or whether it keeps the order of the points. */
export function set(next) {
  const points = next.ordered && orderLost ? nearestFirst(current.points) : current.points
  change({ ...next, points, count: next.ordered === false ? points.length : current.count })
}

/** Take the last change back. */
export function undo() { step(past, future) }
/** Make the last change again that was taken back. */
export function redo() { step(future, past) }
function step(from, to) {
  if (!from.length) return
  to.push({ ...current })
  Object.assign(current, from.pop())
}
/** Tell what undo and redo can do. */
export const memory = () => ({ past: past.length, future: future.length })

/** Return the plan in the form that the page and poe2-tree read. Without an order, nothing tells a reader which point came first. */
export function snapshot({ forReaders = true } = {}) {
  const { title, stages, choices, ascendancy } = current, ordered = current.ordered || !forReaders
  const points = ordered ? current.points : current.points.toSorted((a, b) => a.n.id - b.n.id)
  return {
    ...plan, title, ordered: current.ordered, stages: ordered ? stages : [{ ...stages.at(-1), end: points.length }], choices,
    points: points.map(p => [p.n.id, ordered ? p.group : '', Number(p.goal) + 2 * Number(p.core)]), ascendancy: ascendancy.map(n => n.id),
  }
}

/** Return the page with the points as they are now, for readers. */
export function exported() {
  const title = current.title.replace(/[&<>]/g, c => `&#${c.charCodeAt(0)};`)
  const page = source.replace(/<title>[^<]*/, () => `<title>${title}`)
  const opening = '<script type="application/json" id="plan">', from = page.indexOf(opening) + opening.length
  const text = JSON.stringify({ ...snapshot(), draft: undefined }).replaceAll('<', '\\u003c') // so the first "</" after the plan is its closing tag
  return `<!DOCTYPE html>\n${page.slice(0, from)}${text}${page.slice(page.indexOf('</', from))}\n`
}
