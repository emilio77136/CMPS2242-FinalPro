import { emitter } from './modules/event-emitter.js'
import { state } from './state.js'
import { DataService } from './modules/data-service.js'

function update(key, data) {
  state[key] = data
  render()
}

function formatDate(dateStr) {
  if (!dateStr) return ""

  const d = new Date(dateStr)
  return `${d.getMonth() + 1}/${d.getDate()}/${String(d.getFullYear()).slice(-2)}`
}

// ─────────────────────────────
// EMITTERS
// ─────────────────────────────
emitter.on('holidays:today', d => update('today', d))
emitter.on('holidays:nextHoliday', d => update('nextHoliday', d))
emitter.on('holidays:currentMonth', d => update('currentMonth', d))
emitter.on('holidays:nextMonth', d => update('nextMonth', d))
emitter.on('holidays:occasions', d => update('occasions', d))
emitter.on('holidays:days', d => update('days', d))
emitter.on('holidays:year', d => update('year', d))

// ─────────────────────────────
// BUTTON LOADER
// ─────────────────────────────
window.load = (type) => {
  if (type === 'today') return DataService.getToday()
  if (type === 'next') return DataService.getNextHoliday()
  if (type === 'current') return DataService.getCurrentMonth()
  if (type === 'nextMonth') return DataService.getNextMonth()
  if (type === 'occasions') return DataService.getOccasions()
  if (type === 'days') return DataService.getDays()
  if (type === 'year') return DataService.getYear()
}

// ─────────────────────────────
// RENDER HELPERS
// ─────────────────────────────
function showList(title, arr) {
  if (!arr || arr.length === 0) {
    return `
      <div class="card">
        <h3>${title}</h3>
        <p class="empty">No holidays</p>
      </div>
    `
  }

  return `
    <div class="card">
      <h3>${title}</h3>
      ${arr.map(h => `
        <div class="item">
          <span>${h.occasion || h}</span>
          <span>${h.date ? formatDate(h.date) : ""}</span>
        </div>
      `).join('')}
    </div>
  `
}

function showHoliday(title, h) {
  if (!h) {
    return `
      <div class="card">
        <h3>${title}</h3>
        <p class="empty">No holiday</p>
      </div>
    `
  }

  return `
    <div class="card">
      <h3>${title}</h3>
      <div class="item"><span>Occasion</span><span>${h.occasion}</span></div>
      <div class="item"><span>Day</span><span>${h.day}</span></div>
      <div class="item"><span>Date</span><span>${formatDate(h.date)}</span></div>
    </div>
  `
}

// ─────────────────────────────
// MAIN RENDER
// ─────────────────────────────
function render(content) {
  const app = document.querySelector('#app')
  app.innerHTML = content
}

// ─────────────────────────────
// EVENTS → UI
// ─────────────────────────────
emitter.on('holidays:today', d =>
  render(`
    <div class="card">
      <h3>Today</h3>
      <p>${d.message}</p>
    </div>
  `)
)

emitter.on('holidays:nextHoliday', d =>
  render(showHoliday("Next Holiday", d.next_holiday))
)

emitter.on('holidays:currentMonth', d =>
  render(showList("This Month", d.current_month_holidays))
)

emitter.on('holidays:nextMonth', d =>
  render(showList("Next Month", d.next_month_holidays))
)

emitter.on('holidays:occasions', d =>
  render(showList("Occasions", d.occasions))
)

emitter.on('holidays:days', d =>
  render(showList("Days", d.days))
)

emitter.on('holidays:year', d =>
  render(showList("2026 Holidays", d.holidays_2026))
)
// initial screen
render(`
  <div class="card">
    <h3>Welcome</h3>
    <p>Click a button above to load data</p>
  </div>
`)