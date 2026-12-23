// Small helpers for the elements of the page.
/** Return the element with an id. */
export const $ = id => document.getElementById(id)
/** Run something when the user presses a button. */
export const press = (id, run) => $(id).addEventListener('click', run)
const toast = { timer: 0 }
/** Show a message for a moment. */
export function say(text) {
  $('toast').textContent = text
  $('toast').classList.add('shown')
  clearTimeout(toast.timer)
  toast.timer = setTimeout(() => $('toast').classList.remove('shown'), 2600)
}
