import { emitter } from './event-emitter.js'

const BASE = '/api/holidays'

async function fetchData(url, event) {
  try {
    const res = await fetch(url)
    const data = await res.json()
    emitter.emit(event, data)
  } catch (err) {
    console.error(err)
  }
}

export const DataService = {
  getToday: () => fetchData(`${BASE}/today`, 'holidays:today'),
  getNextHoliday: () => fetchData(`${BASE}/next`, 'holidays:nextHoliday'),
  getCurrentMonth: () => fetchData(`${BASE}/current-month`, 'holidays:currentMonth'),
  getNextMonth: () => fetchData(`${BASE}/next-month`, 'holidays:nextMonth'),
  getOccasions: () => fetchData(`${BASE}/occasions`, 'holidays:occasions'),
  getDays: () => fetchData(`${BASE}/days`, 'holidays:days'),
  getYear: () => fetchData(`${BASE}/year`, 'holidays:year'),
}