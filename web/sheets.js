// The lists of the panel and the text of the tip, as HTML.
import { around, ascended, attributes, bonus, budget, chosen, current, nodes, options, reach, seen, spent, takenAt, tree, visible } from './tree.js'
import { look } from './map.js'

/** Return a text that can stand in HTML. */
export const safe = text => String(text).replace(/[&<>"]/g, c => `&#${c.charCodeAt(0)};`)
const KINDS = [ // the first group that matches an effect holds it
  ['属性', /^\+\S+ (?:力量|敏捷|智慧|任意属性|全属性)(?:和\S+)?$/],
  ['穿刺', /穿刺/], ['召唤生物和图腾', /召唤生物|伙伴|图腾/], ['防御', /闪避|能量护盾|受到的护甲|(?<!粉碎的)护甲(?!破损|完全破损)|偏转|格挡|晕眩门槛|抗性|生命|承受/],
  ['伤害', /伤害|危害|破损|粉碎|暴击|中毒|诅咒|点燃|感电|冰缓|流血/], ['速度', /速度/], ['其他', /[^]/],
]
const TITLES = { notable: '核心天赋', keystone: '基石天赋', ascendancyNotable: '升华天赋' }
const HEADER = { small: 'small', notable: 'notable', keystone: 'keystone', socket: 'socket' }
const NUMBER = /\d+(?:\.\d+)?/g
const MOST_HITS = 40
const groupOf = text => KINDS.findIndex(([, rule]) => rule.test(text))
const linesOf = n => n.kind === 'socket' ? ['放一颗珠宝'] : seen(n).lines
const together = text => text.replace(/ (?=\d)|(?<=\d%?) /g, '\u00a0') // a number stays in the line of its words
const effects = lines => lines.map(x => `<span class="effect">${safe(together(x))}</span>`).join('')
const major = n => /otable|keystone/.test(n.kind)

// ---- tip
function editNote(n) {
  if (options(n).length && around(n).has(n)) return n.any && !chosen(n) ? '点击可以选力量、敏捷或智慧' : '点击改选'
  if (look.loss.length) return look.loss.length > 1 ? `点击退掉，一共退 ${spent(look.loss)} 点` : '点击退掉'
  return look.preview.length ? `点击点亮，要 ${spent(look.preview)} 点` : `<span class="problem">现在点不到</span>`
}
function placeNote(n) {
  const place = current.points.findIndex(p => p.n === n)
  if (current.ascendancy.includes(n)) return '已点'
  if (place < 0) return ''
  return current.ordered ? `第 ${place + 1} 点` : '已点'
}
/** Return what a passive lets a user choose: the choice that is made, or all of them. The name of a passive tells its attribute already. */
function picksHtml(n) {
  if (n.any) return ''
  const list = chosen(n) ? [chosen(n)] : options(n)
  return list.map(o => `<span class="pick"><b>${safe(o.name)}</b>${effects(o.lines)}</span>`).join('')
}
/** Return the tip of a passive. In a plan that is being changed, it tells what a click does. */
export function tipHtml(n, editing) {
  const notes = [placeNote(n), editing ? editNote(n) : ''].filter(Boolean)
  return `<strong class="${HEADER[n.kind] ?? 'ascendancy'}">${safe(seen(n).name)}</strong>${TITLES[n.kind] ? `<span class="kind">${TITLES[n.kind]}</span>` : ''}`
    + effects(linesOf(n)) + picksHtml(n) + (notes.length ? `<span class="order">${notes.join('<br>')}</span>` : '')
}
const face = (icon, words) => `<canvas class="icon small" data-face="${icon}"></canvas>${words}`
/** Return the box in which a user chooses an attribute, or leaves it open. */
function attributeHtml(n) {
  const faces = [[n.icon, '任意', 'any'], ...options(n).map((o, k) => [tree.icons[o.icon], o.name, k])], now = current.choices[n.id] ?? 'any'
  return `<strong class="small">属性 +5</strong><div class="faces">`
    + faces.map(([icon, name, k]) => `<button class="face" data-pick="${k}" aria-pressed="${k === now}">${face(icon, name)}</button>`).join('')
    + '</div><button class="back" data-pick="back">退掉这一点</button>'
}
/** Return the box in which a user makes the choice of a passive. */
export function choiceHtml(n) {
  if (n.any) return attributeHtml(n)
  return `<strong class="ascendancy">${safe(n.name)}</strong><span class="kind">选一个</span>`
    + options(n).map((o, k) => `<button class="pick" data-pick="${k}" aria-pressed="${o === chosen(n)}"><b>${safe(o.name)}</b>${effects(o.lines)}</button>`).join('')
    + '<button class="back" data-pick="back">退掉这一点</button>'
}

// ---- lists
/** Tell whether a row repeats the one before it, with no point between them. */
const repeats = (row, last) => last?.end === row.end - 1 && ['stage', 'group', 'name', 'effect'].every(k => row[k] === last[k])
/** Return the points in their order as rows, and the points after the last row. A row also tells which points lie on the way to it. */
function orderRows() {
  const rows = [], { stages } = current
  let stage = 0, between = []
  current.points.forEach((p, k) => {
    while (k >= stages[stage].end && stage < stages.length - 1) stage += 1
    const { name, lines } = seen(p.n)
    if (!p.goal) { between.push(name); return }
    const last = rows.at(-1), row = { p, stage, between, group: p.group, name, effect: lines.join('；'), times: 1, end: k + 1 }
    if (repeats(row, last)) Object.assign(last, { times: last.times + 1, end: row.end })
    else rows.push(row)
    between = []
  })
  return [rows, between]
}
/** Return one passive as a row with its icon. number tells when it is taken. */
function rowOf(n, { number = '', times = 1, core = false, end = 0, more = '' } = {}) {
  return `<button type="button" class="step${end > current.count ? ' later' : ''}" data-id="${n.id}" data-end="${end}"><canvas class="icon ${n.kind}" data-icon="${n.id}"></canvas>`
    + `<span><span class="name${core ? ' core' : ''}">${safe(seen(n).name)}${times > 1 ? ` ×${times}` : ''}</span>${effects(linesOf(n))}${more}</span>`
    + `<span class="number">${number}</span></button>`
}
/** Return all points without their order: equal ones together, the large ones first. */
function looseSheet(editing) {
  const found = new Map()
  for (const { n, core } of current.points) {
    const { name, lines } = seen(n), key = `${name}|${lines.join('；')}`, row = found.get(key) ?? { n, core: false, times: 0 }
    found.set(key, { ...row, core: row.core || core, times: row.times + 1 })
  }
  const rows = [...found.values()].toSorted((a, b) => major(b.n) - major(a.n) || b.times - a.times)
  return rows.map(r => rowOf(r.n, r)).join('') || empty(editing)
}
const empty = editing => `<p class="note">${editing ? '在右边的天赋树上点一个天赋，路上的点会自动补齐。' : '还没有点天赋。'}</p>`
/** Name the points on the way to a passive, equal ones together. */
function wayHtml(names) {
  const times = [...new Set(names)].map(name => [name, names.filter(x => x === name).length])
  return names.length ? `<p class="way">路上 ${names.length} 点：${times.map(([name, k]) => safe(name) + (k > 1 ? ` ×${k}` : '')).join('、')}</p>` : ''
}
/** Tell that a list stops at the slider. */
const partHtml = () => current.count < current.points.length ? `<p class="note">只算滑块前的 ${current.count} 点，全部有 ${current.points.length} 点。</p>` : ''
function orderSheet(editing) {
  if (!current.ordered) return looseSheet(editing)
  const [rows, rest] = orderRows()
  let html = '', stage = -1, group = ''
  for (const row of rows) {
    if (row.stage !== stage) {
      ({ stage } = row)
      group = ''
      if (current.stages.length > 1) html += `<h2>${safe(current.stages[stage].name)}<small>到第 ${current.stages[stage].end} 点</small></h2>`
    }
    if (row.group !== group) {
      ({ group } = row)
      html += `<h3>${safe(group || '自己加的点')}</h3>`
    }
    html += wayHtml(row.between) + rowOf(row.p.n, { number: row.end, times: row.times, core: row.p.core, end: row.end })
  }
  return html + wayHtml(rest) || empty(editing)
}
function coreSheet(editing) {
  const { count, points, ordered } = current, groups = KINDS.map(([title]) => [title, []]), rank = p => points.indexOf(p) + 1
  const all = points.slice(0, count).filter(p => major(p.n))
  for (const p of all) groups[groupOf(p.n.lines.join(' '))][1].push(p)
  if (!all.length) return partHtml() || empty(editing)
  return partHtml() + groups.filter(([, list]) => list.length).map(([title, list]) => `<h2>${title}<small>${list.length} 个</small></h2>`
    + list.map(p => rowOf(p.n, { number: ordered ? rank(p) : '', core: p.core, end: rank(p) })).join('')).join('')
}
/** Return the sum of the effects as [text, value]. An effect without exactly one number stays as it is. */
function sums() {
  const found = new Map()
  for (const line of current.points.slice(0, current.count).flatMap(p => seen(p.n).lines)) {
    const numbers = line.match(NUMBER) ?? [], text = numbers.length === 1 ? line.replace(NUMBER, '{}') : line
    found.set(text, numbers.length === 1 ? (found.get(text) ?? 0) + Number(numbers[0]) : null)
  }
  return [...found]
}
function sumRow([text, value]) {
  const at = text.match(/^(.+?)\s*(\+?\{\}%?)$/) ?? (text.startsWith('+{}') ? [0, text.replace(/^\+\{\}%?\s*/, ''), text.match(/^\+\{\}%?/)[0]] : null)
  const filled = part => safe(part.replace('{}', Math.round(value * 100) / 100))
  return value === null || !at ? `<p class="whole">${filled(text)}</p>` : `<p><span>${safe(at[1])}</span><b>${filled(at[2])}</b></p>`
}
/** Return the buttons that choose an attribute for every point that is still open. */
function allHtml() {
  const open = attributes(true).length, faces = tree.attribute.choices.map((o, k) => `<button class="face" data-all="${k}">${face(tree.icons[o.icon], o.name)}</button>`)
  return (open ? `<div class="all"><span>${open} 点任意属性，全部选</span><div class="faces">${faces.join('')}</div></div>` : '')
    + (attributes(false).length ? '<button class="back" data-all="">全部改回任意属性</button>' : '')
}
function totalsSheet(editing) {
  const groups = KINDS.map(([title]) => [title, []])
  for (const [text, value] of sums()) groups[groupOf(text)][1].push([text, value])
  const body = groups.filter(([, rows]) => rows.length).map(([title, rows]) => `<h2>${title}</h2>${rows.toSorted((a, b) => (b[1] ?? -1) - (a[1] ?? -1)).map(sumRow).join('')}${editing && title === '属性' ? allHtml() : ''}`)
  return body.length ? `${partHtml()}<div class="totals">${body.join('')}</div><p class="note">不含升华、装备和珠宝。</p>` : empty(editing)
}
function ascendancySheet() {
  const more = n => chosen(n) ? `<span class="picked">选了${safe(chosen(n).name)}</span>${effects(chosen(n).lines)}` : ''
  const rows = current.ascendancy.map(n => rowOf(n, { core: n.kind === 'ascendancyNotable', more: more(n) })).join('')
  return `<h2>${safe(tree.ascendancy)}<small>${spent(current.ascendancy)}/${tree.limit} 点</small></h2>${rows || '<p class="note">升华在天赋树正中间。</p>'}`
}
const sheets = { order: orderSheet, core: coreSheet, totals: totalsSheet, ascendancy: ascendancySheet }
/** Return the list of a tab. */
export const sheetHtml = (tab, editing) => sheets[tab](editing)

// ---- search
/** Return the passives whose name or effects hold every word. */
export function search(text) {
  const words = text.trim().toLowerCase().split(/\s+/).filter(Boolean)
  const all = n => [n, ...n.any ? [seen(n)] : options(n)].map(x => `${x.name} ${x.lines.join(' ')}`).join(' ').toLowerCase()
  return words.length ? nodes.filter(n => n.kind !== 'start' && visible(n) && words.every(w => all(n).includes(w))) : []
}
/** Return the hits as rows: the large passives first, then the near ones. */
export function hitsHtml(hits) {
  const ways = [reach(ascended()), reach(takenAt(current.count))]
  const far = n => ways.find(w => w.has(n))?.get(n).cost ?? Infinity
  const rows = hits.toSorted((a, b) => major(b) - major(a) || far(a) - far(b)).slice(0, MOST_HITS)
  const label = n => ({ 0: '已点', Infinity: '' })[far(n)] ?? `${far(n)} 点`
  return rows.map(n => rowOf(n, { number: label(n) })).join('') + (hits.length > rows.length ? `<p class="note">还有 ${hits.length - rows.length} 个，加一个词缩小范围。</p>` : '')
}
/** Return how many points are taken, in a few letters. */
export const tallyHtml = stage => `<b${current.count > budget(stage) ? ' class="over"' : ''}>${current.count}</b>/${budget(stage)} 点`
/** Return how many points are taken, of how many, and for a user who changes the plan also how many are left. */
export function countHtml(stage, editing) {
  const most = budget(stage), over = current.count - most, notes = []
  if (over > 0) notes.push(`超出 ${over} 点`)
  if (editing && over <= 0) notes.push(over ? `还能点 ${-over} 点` : '点数正好用完')
  if (bonus()) notes.push(`含升华给的 ${bonus()} 点`)
  return `<b${over > 0 ? ' class="over"' : ''}>${current.count}</b><span> / ${most}<i> 点</i></span>${notes.length ? `<small>${notes.join('，')}</small>` : ''}`
}
