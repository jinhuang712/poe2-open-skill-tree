// The stages of a plan: their names under the slider, and the form that changes them.
import { current, dropStage, editStage, levelled, levelOf, split } from './tree.js'
import { safe } from './sheets.js'
import { $, press, say } from './dom.js'

/** Move labels apart that would lie on each other. Each one is [middle, width], from left to right. */
function spread(labels, width) {
  let limit = width
  for (const label of labels.toReversed()) {
    label[0] = Math.min(label[0], limit - label[1] / 2)
    limit = label[0] - label[1] / 2
  }
}
/** Write the names of the stages under the slider. The longest one gives way when there is no room. */
export function drawStops() {
  const last = current.points.length, rail = $('stops').parentElement.clientWidth, knob = 34
  const middle = s => knob / 2 + (rail - knob) * (last ? s.end / last : 1)
  $('stops').innerHTML = current.stages.map((s, k) => `<i style="left:${middle(s)}px"></i><button data-stage="${k}" aria-pressed="${s.end === current.count}">${safe(s.name)}</button>`).join('')
  const buttons = [...$('stops').querySelectorAll('button')], wide = b => b.offsetWidth
  const widest = buttons.toSorted((a, b) => wide(b) - wide(a))[0], extra = buttons.reduce((sum, b) => sum + wide(b), 0) - rail
  if (extra > 0) widest.style.width = `${wide(widest) - extra}px`
  const labels = buttons.map((b, k) => [middle(current.stages[k]), wide(b)])
  spread(labels, rail)
  buttons.forEach((b, k) => { b.style.left = `${Math.max(labels[k][1] / 2, labels[k][0])}px` })
}

function openStage(k) {
  const s = current.stages[k]
  $('stage').hidden = false
  $('stage').dataset.stage = k
  $('stageName').value = s.name
  $('stageLevel').value = levelled(s.budget) ? levelOf(s.budget) : ''
  $('drop').hidden = k === current.stages.length - 1
  const bar = $('bar').getBoundingClientRect(), label = $('stops').querySelectorAll('button')[k].getBoundingClientRect(), wide = $('stage').offsetWidth
  $('stage').style.left = `${Math.max(0, Math.min((label.left + label.right) / 2 - bar.left - wide / 2, bar.width - wide))}px`
  $('stageName').select()
}
/** Let the user move the slider to a stage and change stages. go moves the slider, and changed brings the page up to date. */
export function stageForm({ editing, go, changed }) {
  $('stops').addEventListener('click', e => {
    const k = Number(e.target.dataset.stage), end = current.stages[k]?.end
    if (end === undefined) return
    if (editing() && end === current.count) openStage(k)
    else go(end)
  })
  $('stage').addEventListener('submit', e => {
    e.preventDefault()
    const k = Number($('stage').dataset.stage), old = current.stages[k], name = $('stageName').value
    editStage(k, { name: name === old.name ? '' : name, level: Number($('stageLevel').value) })
    $('stage').hidden = true
    changed()
    const wrong = current.stages.findIndex((s, i) => i > 0 && s.budget < current.stages[i - 1].budget)
    if (wrong > 0) say(`「${current.stages[wrong].name}」的点数比前一个阶段少，检查一下等级`)
  })
  press('drop', () => { dropStage(Number($('stage').dataset.stage)); $('stage').hidden = true; changed() })
  press('split', () => { const problem = split(); if (problem) say(problem); else changed() })
}
