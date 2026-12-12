const upload = document.querySelector('#upload')
const search = document.querySelector('#search')
const notice = document.querySelector('#notice')
const report = document.querySelector('#report')
const summary = document.querySelector('#summary')
const api = '/api/v1/'
const labels = { PASSED: 'Пройдено', FAILED: 'Ошибка', PENDING: 'Нет отчёта' }

function node(tag, text, className = '') {
  const item = document.createElement(tag)
  item.textContent = text
  item.className = className
  return item
}

async function request(path, options) {
  const response = await fetch(api + path, options)
  const data = await response.json()
  if (!response.ok) throw Object.assign(new Error(data.message), data)
  return data
}

async function action(button, run) {
  notice.replaceChildren()
  button.disabled = true
  try {
    await run()
  } catch (error) {
    notice.textContent = error.message
    if (error.submission_id) {
      notice.append(' ' + error.submission_id + ' ', retryButton(error.submission_id))
    }
  } finally {
    button.disabled = false
  }
}

function retryButton(id) {
  const button = node('button', 'Повторить анализ')
  button.onclick = () => action(button, async () => {
    const result = await request('submissions/' + id + '/analyze', {method: 'POST'})
    showReport(result.submission, result.report)
    await showSummary(result.submission.assignment_id)
  })
  return button
}

function showReport(sub, data) {
  report.hidden = false
  const heading = node('div', '', 'top')
  heading.append(node('h2', sub.filename), node('strong', labels[data.status], data.status))
  const link = node('a', 'Ссылка на отчёт ↗')
  link.href = '/reports/' + sub.id
  const meta = node('small', [sub.student_id, sub.assignment_id, new Date(sub.submitted_at).toLocaleString(), sub.id].join(' · ') + ' · ')
  meta.append(link)
  report.replaceChildren(heading, meta)
  for (const check of data.checks) {
    const line = node('div', '', 'line')
    line.append(node('b', check.name), node('span', check.message),
      node('strong', check.passed ? 'Пройдено' : 'Ошибка', check.passed ? 'PASSED' : 'FAILED'))
    report.append(line)
  }
}

async function showSummary(id) {
  search.elements.assignment.value = id
  summary.replaceChildren()
  const data = await request('assignments/' + encodeURIComponent(id) + '/reports')
  summary.append(node('small', 'Всего: ' + data.items.length + ' · Пройдено: ' + data.passed +
    ' · С ошибками: ' + data.failed + ' · Без отчёта: ' + data.pending))
  for (const item of data.items) {
    const sub = item.submission
    const line = node('div', '', 'line')
    line.append(node('b', sub.student_id), node('span', sub.filename + ' · ' + new Date(sub.submitted_at).toLocaleString()),
      node('strong', labels[item.status], item.status))
    if (item.report) {
      const link = node('a', 'Отчёт ↗')
      link.href = '/reports/' + sub.id
      line.append(link)
    } else {
      line.append(retryButton(sub.id))
    }
    summary.append(line)
  }
}

upload.onsubmit = event => {
  event.preventDefault()
  report.hidden = true
  action(event.submitter, async () => {
    const result = await request('submissions', {method: 'POST', body: new FormData(upload)})
    showReport(result.submission, result.report)
    await showSummary(result.submission.assignment_id)
  })
}
search.onsubmit = event => {
  event.preventDefault()
  action(event.submitter, () => showSummary(search.elements.assignment.value.trim()))
}
if (location.pathname.startsWith('/reports/')) {
  const path = 'submissions/' + location.pathname.split('/').pop()
  action(upload.querySelector('button'), async () => {
    const sub = await request(path)
    showReport(sub, await request(path + '/report'))
    await showSummary(sub.assignment_id)
  })
}
