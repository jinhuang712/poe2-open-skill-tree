// Chooses a character, and turns this file into the page of its tree. internal/page joins the parts in the same way.
(() => {
  const STORE = 'poe2-open-skill-tree', LEVEL = 100, POINTS = 123
  const $ = id => document.getElementById(id), read = id => JSON.parse($(id).textContent)
  const library = read('library'), gallery = read('gallery')
  const HINT = $('hint').textContent, LOST = '网络断开了，天赋树没有加载完。请再选一次。'
  const NONE = { title: '', id: 0, limit: 0, start: null, nodes: [], lines: [], free: [], choices: {}, needs: {}, when: {}, either: [], opens: {}, gates: {} }
  const safe = text => String(text).replace(/[&<>"]/g, c => `&#${c.charCodeAt(0)};`)
  const pack = value => JSON.stringify(value).replaceAll('<', '\\u003c')

  function character(name, ascendancy) {
    const own = library.classes[name], inner = library.ascendancies[ascendancy] ?? NONE
    const { kinds, glows, names, effects, icons, frames, patterns, attribute } = library
    const { limit, free, choices, needs, when, either, opens, gates } = inner
    return {
      kinds, glows, names, effects, icons, frames, patterns, attribute, className: own.title, classId: own.id, start: own.start,
      nodes: [...library.nodes, ...own.nodes, ...inner.nodes], lines: [...library.lines, ...inner.lines],
      ascendancy: inner.title, ascendancyId: inner.id, ascendancyStart: inner.start, limit, free, choices, needs, when, either, opens, gates,
    }
  }
  function art(name, ascendancy) {
    const [sheet, places] = gallery.sheets[ascendancy] ?? [null, {}], { images, lines, tree, glow } = gallery
    return { images: { ...images, portrait: gallery.portraits[ascendancy || name], ...sheet && { ascendancy: sheet } }, lines, tree, glow, ascendancy: places }
  }

  // ---- images: this file holds them all, but a website keeps them in files of their own
  const held = new Map()
  const written = body => new Promise(done => { const reader = new FileReader(); reader.addEventListener('load', () => done(reader.result)); reader.readAsDataURL(body) })
  /** Return an image as text, because a saved page must work alone, or null when the network fails. Another try loads it again. */
  function load(url) {
    if (url.startsWith('data:')) return url
    const lost = () => { held.delete(url); return null }
    if (!held.has(url)) held.set(url, fetch(url).then(answer => answer.ok ? answer.blob().then(written) : lost()).catch(lost))
    return held.get(url)
  }
  /** Return the art of a character with its images as text, or null when one of them is lost. */
  async function loaded(own) {
    let count = 0
    const all = Object.entries(own.images), tell = () => { $('hint').textContent = `正在加载天赋树（${count}/${all.length}）` }
    tell()
    const images = await Promise.all(all.map(async ([, url]) => { const body = await load(url); count += 1; tell(); return body }))
    return images.includes(null) ? null : { ...own, images: Object.fromEntries(all.map(([key], k) => [key, images[k]])) }
  }
  /** Show the page of a plan in place of this one, or return why that failed. After document.write, Chrome no longer tells when the pointer leaves an element. */
  async function open(plan) {
    document.body.inert = true
    const own = await loaded(art(plan.class, plan.ascendancyName))
    document.body.inert = false
    if (!own) return $('hint').textContent = LOST
    const parts = { title: safe(plan.title), plan: pack(plan), tree: pack(character(plan.class, plan.ascendancyName)), art: pack(own) }
    const page = read('frame').replace(/\{\{(\w+)\}\}/g, (_, key) => parts[key])
    const next = new DOMParser().parseFromString(page, 'text/html').documentElement
    document.documentElement.replaceChildren(...[...next.childNodes].map(n => document.adoptNode(n)))
    scrollTo(0, 0)
    const still = document.querySelector('script:not([type])'), script = document.createElement('script') // a parsed script does not run
    script.textContent = still.textContent
    still.replaceWith(script)
  }
  window.pageOf = (name, ascendancy) => ({ tree: character(name, ascendancy), art: art(name, ascendancy) }) // for check_page.js

  // ---- plans in this browser
  function saved() {
    try {
      return JSON.parse(localStorage.getItem(STORE) ?? '{}')
    } catch (error) { // the browser keeps nothing for this file, or something else wrote there
      if (error instanceof DOMException || error instanceof SyntaxError) return {}
      throw error
    }
  }
  const titleOf = (name, ascendancy) => library.ascendancies[ascendancy]?.title || library.classes[name].title
  /** Start a plan. The plan that the user came from keeps its points when the class stays the same. */
  function begin(name, ascendancy) {
    const draft = Date.now().toString(36), title = titleOf(name, ascendancy)
    const fresh = { title, ordered: true, stages: [{ name: `${LEVEL} 级`, budget: POINTS, end: 0 }], points: [] }
    const own = before?.class === name ? { ...before, title: before.title === titleOf(name, before.ascendancyName) ? title : before.title } : fresh
    const choices = Object.fromEntries(own.points.filter(([n]) => n in (own.choices ?? {})).map(([n]) => [n, own.choices[n]])) // the attributes stay
    const plan = { ...own, class: name, ascendancyName: ascendancy, ascendancy: [], choices, draft }
    if (plan.points.length) keep({ ...saved(), [draft]: { plan, time: Date.now() } })
    history.replaceState(null, '', `#${draft}`)
    open(plan)
  }
  function keep(all) {
    try {
      localStorage.setItem(STORE, JSON.stringify(all))
    } catch (error) { // the browser keeps nothing for this file, and the page of the plan says so
      if (!(error instanceof DOMException)) throw error
    }
  }
  const gone = new Map() // deleted plans, which stay in the list until this page closes, so that a wrong click loses nothing
  function drop(id) {
    const { [id]: entry, ...rest } = saved()
    if (!entry) return
    gone.set(id, entry)
    keep(rest)
    list()
  }
  function restore(id) {
    keep({ ...saved(), [id]: gone.get(id) })
    gone.delete(id)
    list()
  }
  const sizeOf = plan => `${plan.points.length} 点${plan.ascendancy.length ? `，升华 ${plan.ascendancy.length} 个天赋` : ''}`
  function rowOf([id, { plan, time }]) {
    if (gone.has(id)) return `<li class="gone"><span>已删除「${safe(plan.title)}」</span><button class="remove" data-restore="${safe(id)}">恢复</button></li>`
    return `<li><button class="open" data-open="${safe(id)}"><img class="stamp" src="${gallery.portraits[plan.ascendancyName || plan.class]}" alt="">`
      + `<b>${safe(plan.title)}</b><small>${titleOf(plan.class, plan.ascendancyName)}，${sizeOf(plan)}，${new Date(time).toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })}</small></button>`
      + `<button class="remove" data-remove="${safe(id)}" aria-label="删除 ${safe(plan.title)}">删除</button></li>`
  }
  function list() {
    const all = [...Object.entries(saved()), ...gone].toSorted(([, a], [, b]) => b.time - a.time)
    $('saved').hidden = !all.length
    $('builds').innerHTML = all.map(rowOf).join('')
  }

  // ---- doors
  const pathsOf = own => own.ascendancies.map(a => `<button data-ascendancy="${a}"><img class="face" src="${gallery.portraits[a]}" alt="">${library.ascendancies[a].title}</button>`).join('')
  /** Tell what happens to the plan that the user came from, when the user chooses an ascendancy of a class. */
  function hintOf(name) {
    if (!before?.points.length) return HINT
    if (name !== before.class) return `选别的职业会新建一份加点。「${before.title}」仍在下面。`
    return `在${library.classes[name].title}里换升华会另存一份，保留已点的 ${before.points.length} 点，升华要重新点。原来的加点仍在下面。`
  }
  function show(door) {
    for (const other of document.querySelectorAll('.door')) {
      other.classList.toggle('open', other === door)
      other.querySelector('.name').setAttribute('aria-expanded', other === door)
      if (other !== door) other.querySelector('.paths')?.remove()
    }
    $('hint').textContent = hintOf(door.dataset.class)
    if (!door.querySelector('.paths')) door.insertAdjacentHTML('beforeend', `<div class="paths">${pathsOf(library.classes[door.dataset.class])}<button class="none" data-ascendancy="">先不选升华</button></div>`)
  }
  function choose() {
    $('classes').innerHTML = Object.entries(library.classes).map(([name, own]) => `<div class="door" data-class="${name}"><img class="art" src="${gallery.portraits[name]}" alt=""><button class="name">${own.title}</button></div>`).join('')
    $('classes').addEventListener('click', e => {
      const door = e.target.closest('.door'), path = e.target.closest('[data-ascendancy]')
      if (path) begin(door.dataset.class, path.dataset.ascendancy)
      else if (door) show(door)
    })
    $('builds').addEventListener('click', e => {
      const { open: id, remove, restore: back } = e.target.closest('button')?.dataset ?? {}
      if (remove) drop(remove)
      if (back) restore(back)
      if (!id) return
      history.replaceState(null, '', `#${id}`)
      open(saved()[id].plan)
    })
    show(document.querySelector(`[data-class="${before?.class ?? Object.keys(library.classes)[0]}"]`))
    list()
    addEventListener('load', () => Object.values(gallery.images).forEach(load)) // every character needs these, so they load while the user chooses
  }

  const [, id, leaving] = location.hash.match(/^#(\w+)(!?)$/) ?? [], last = saved()[id]?.plan
  const before = leaving ? last : null // the user wants another character; otherwise the page was loaded again while a plan was open
  if (last && !leaving) open(last).then(lost => { if (lost) { choose(); $('hint').textContent = lost } })
  else choose()
})()
