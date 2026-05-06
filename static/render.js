import { state } from './state.js'

function formatDate(dateStr) {
  if (!dateStr) return ''
  return new Date(dateStr).toDateString()
}

function safeArray(data) {
  return Array.isArray(data) ? data : []
}

export function render() {
  const app = document.querySelector('#app')
  if (!app) return

  const today = state.today
  const nextHoliday = state.nextHoliday
  const currentMonth = state.currentMonth?.current_month_holidays
  const nextMonth = state.nextMonth?.next_month_holidays
  const occasions = state.occasions?.occasions
  const days = state.days?.days

  app.innerHTML = `
    <section>
      <div class="card ${today?.is_holiday ? 'success' : 'danger'}">
        <h3>Today</h3>
        <p>${today?.message || ''}</p>
      </div>

      <div class="card">
        <h3>Next Holiday</h3>
        <div class="item">
          <span>${nextHoliday?.next_holiday?.occasion || ''}</span>
          <span>${formatDate(nextHoliday?.next_holiday?.date)}</span>
        </div>
      </div>
    </section>

    <section>
      <div class="card">
        <h3>Current Month</h3>
        ${safeArray(currentMonth).map(h => `
          <div class="item">
            <span>${h.occasion}</span>
            <span>${formatDate(h.date)}</span>
          </div>
        `).join('')}
      </div>

      <div class="card">
        <h3>Next Month</h3>
        ${safeArray(nextMonth).map(h => `
          <div class="item">
            <span>${h.occasion}</span>
            <span>${formatDate(h.date)}</span>
          </div>
        `).join('')}
      </div>
    </section>

    <section>
      <div class="card">
        <h3>Occasions</h3>
        ${safeArray(occasions).map(o => `<div class="item">${o}</div>`).join('')}
      </div>

      <div class="card">
        <h3>Days</h3>
        ${safeArray(days).map(d => `<div class="item">${d}</div>`).join('')}
      </div>
    </section>
  `
}