let distros = [], items = [], tab = 'wsl', timer, seq = 0

async function api(path, method = 'GET', body) {
  const write = method !== 'GET'
  if (write) busy(1)
  try {
    const r = await fetch('/api/' + path, { method, headers: { 'X-Guaiva': '1' }, body: body && JSON.stringify(body), signal: AbortSignal.timeout(80000) })
    const d = await r.json()
    if (!r.ok) throw Error(d.error)
    return d
  } catch (e) { toast(e.message, 'error'); throw e } finally { if (write) busy(-1) }
}
const act = async (path, method, body, msg) => { await api(path, method, body); toast(msg); await refresh() }
const open = async (distro, app) => { await api('open', 'POST', { distro, app }); toast('Membuka ' + app) }
const names = () => distros.map(d => [d.name, d.name])

const logo = name => { const key = ['ubuntu', 'debian', 'kali', 'alpine', 'fedora', 'arch', 'opensuse'].find(k => name.toLowerCase().includes(k)) || 'default'; return el('img', { className: 'logo', alt: '', src: `img/distro/${key}.svg` }) }

function field(f) {
  const input = f.options
    ? el('select', { className: 'form-select', name: f.name }, ...f.options.map(([v, t]) => new Option(t, v)))
    : el('input', { className: f.type === 'checkbox' ? 'form-check-input' : 'form-control', name: f.name, type: f.type || 'text', placeholder: f.label, value: f.value || '' })
  return f.type === 'checkbox'
    ? el('div', { className: 'col-auto form-check form-switch align-self-center ms-2' }, input, el('label', { className: 'form-check-label', textContent: f.label }))
    : el('div', { className: 'col-md form-floating' }, input, el('label', { textContent: f.label }))
}
function form(fields, label, submit) {
  const node = el('form', { className: 'row g-2 mb-3' }, ...fields.map(field), el('div', { className: 'col-auto align-self-center' }, el('button', { className: 'btn btn-primary', textContent: label })))
  node.onsubmit = async e => { e.preventDefault(); const v = {}; for (const i of node.elements) if (i.name) v[i.name] = i.type === 'checkbox' ? i.checked : i.type === 'number' ? Number(i.value) : i.value; try { await submit(v) } catch {} }
  return node
}
async function projects(distro) {
  const list = await api('recents?distro=' + encodeURIComponent(distro))
  const modal = bootstrap.Modal.getOrCreateInstance($('#projects'))
  const launch = async path => { await api('open', 'POST', { distro, app: 'vscode', path }); modal.hide() }
  const draw = q => $('#projects .list-group').replaceChildren(...list.filter(p => p.path.toLowerCase().includes(q.toLowerCase())).map(p =>
    el('button', { type: 'button', className: 'list-group-item list-group-item-action', onclick: () => launch(p.path).catch(() => {}) },
      el('div', { className: 'fw-semibold', textContent: p.path.split('/').pop() || p.path }),
      el('small', { className: 'text-body-secondary text-break', textContent: p.path }))))
  $('#projects .modal-title').textContent = 'Project di ' + distro
  $('#projects input').value = ''
  $('#projects input').oninput = e => draw(e.target.value)
  $('#blank').onclick = () => launch('').catch(() => {})
  $('#empty').hidden = list.length > 0
  draw('')
  modal.show()
}

const task = (t, action, msg) => act('tasks/action', 'POST', { name: t.name, action }, msg)
const distroActions = d => [['Terminal', 'terminal', () => open(d.name, 'terminal')], ['Project VS Code', 'code', () => projects(d.name)], ['Explorer', 'folder', () => open(d.name, 'explorer')]]

const views = {
  wsl: {
    title: 'WSL', icon: 'terminal', path: 'distros', actions: distroActions,
    form: () => form([{ name: 'distro', label: 'Distro', options: names() }, { name: 'url', label: 'HTTP proxy, kosongkan untuk hapus' }], 'Simpan proxy', v => act('proxy', 'POST', v, 'Proxy disimpan'))
  },
  ports: {
    title: 'Port aktif', icon: 'ports', path: 'ports', heads: ['Port', 'Sumber', 'Proses', 'PID'],
    cells: p => [String(p.port), p.source, p.process || '-', String(p.pid || '-')],
    actions: p => p.pid ? [['Matikan proses', 'power', async () => { if (await ask(`Matikan ${p.process || 'proses'} (PID ${p.pid}) di port ${p.port}?`)) await act('ports/kill', 'POST', p, 'Proses dimatikan') }]] : []
  },
  forwards: {
    title: 'Penerusan port', icon: 'forward', path: 'forwards', heads: ['Windows', 'Tujuan', 'Startup'],
    form: () => form([{ name: 'distro', label: 'Distro', options: names() }, { name: 'listen', label: 'Port Windows', type: 'number' }, { name: 'target', label: 'Port WSL', type: 'number' }, { name: 'startup', label: 'Aktif saat startup', type: 'checkbox' }], 'Teruskan port', v => act('forwards', 'POST', v, 'Port diteruskan')),
    cells: f => [String(f.listen), `${f.distro}:${f.target}`, status(f.startup ? 'Aktif' : 'Tidak', f.startup ? 'ok' : 'off')],
    actions: f => [['Hapus aturan', 'trash', async () => { if (await ask(`Hapus penerusan port ${f.listen}?`)) await act('forwards', 'DELETE', f, 'Aturan dihapus') }]]
  },
  tasks: {
    title: 'Crontab', icon: 'clock', path: 'tasks', heads: ['Tugas', 'Jadwal', 'Status', 'Hasil', 'Terakhir', 'Berikutnya'],
    form: () => form([{ name: 'name', label: 'Nama' }, { name: 'cron', label: 'Cron', value: '*/5 * * * *' }, { name: 'distro', label: 'Jalankan di', options: [['', 'Windows'], ...names()] }, { name: 'command', label: 'Perintah' }, { name: 'admin', label: 'Admin', type: 'checkbox' }], 'Simpan tugas', v => act('tasks', 'POST', v, 'Tugas disimpan')),
    cells: t => [t.name, t.cron, status(t.state, t.state === 'Disabled' ? 'off' : t.state === 'Hilang' ? 'bad' : 'ok'), String(t.result ?? '-'), t.last || '-', t.next || '-'],
    actions: t => {
      const off = t.state === 'Disabled'
      return [['Jalankan', 'play', () => task(t, 'run', 'Tugas dijalankan')],
        [off ? 'Aktifkan' : 'Nonaktifkan', 'power', () => task(t, off ? 'enable' : 'disable', off ? 'Diaktifkan' : 'Dinonaktifkan')],
        ['Edit', 'edit', () => { for (const i of $('#tools form').elements) if (i.name) i[i.type === 'checkbox' ? 'checked' : 'value'] = t[i.name] }],
        ['Hapus', 'trash', async () => { if (await ask(`Hapus tugas ${t.name}?`)) await task(t, 'delete', 'Tugas dihapus') }]]
    }
  }
}

function draw() {
  const v = views[tab], q = $('#search').value.trim().toLowerCase(), box = $('#data'), top = box.scrollTop
  const list = items.filter(x => Object.values(x).join(' ').toLowerCase().includes(q))
  const empty = q ? 'Tidak ada yang cocok dengan pencarian' : 'Belum ada data'
  if (tab === 'wsl') {
    box.replaceChildren(el('div', { className: 'row g-3 m-0' }, ...(list.length ? list.map(d => el('div', { className: 'col-md-6 col-lg-4' }, bindMenu(el('div', { className: 'card card-distro h-100 shadow-sm' }, el('div', { className: 'card-body' },
      el('div', { className: 'd-flex align-items-center gap-2 mb-3' }, logo(d.name), el('h2', { className: 'h5 mb-0 me-auto text-break', textContent: d.name }), more(() => distroActions(d))),
      el('div', { className: 'd-flex align-items-center gap-2 flex-wrap' }, status(d.state, d.state === 'Running' ? 'ok' : 'off'), `WSL ${d.version}${d.default ? ', default' : ''}`))), () => distroActions(d)))) : [el('p', { textContent: empty })])))
  } else {
    const rows = list.map(x => bindMenu(el('tr', {}, ...v.cells(x).map(c => el('td', {}, c)), el('td', { className: 'text-end' }, more(() => v.actions(x)))), () => v.actions(x)))
    box.replaceChildren(el('table', { className: 'table table-hover align-middle bg-white mb-0' },
      el('thead', {}, el('tr', {}, ...[...v.heads, ''].map(h => el('th', { textContent: h })))),
      el('tbody', {}, ...(rows.length ? rows : [el('tr', {}, el('td', { colSpan: v.heads.length + 1, textContent: empty }))]))))
  }
  box.scrollTop = top
}

function syncDistros() {
  const select = $('#tools select[name=distro]')
  if (!select) return
  const value = select.value
  select.replaceChildren(...(tab === 'tasks' ? [['', 'Windows'], ...names()] : names()).map(([v, t]) => new Option(t, v)))
  if ([...select.options].some(o => o.value === value)) select.value = value
}

async function refresh(loud) {
  clearTimeout(timer)
  const id = ++seq
  if (loud) busy(1)
  try {
    if (loud || !distros.length) { distros = await api('distros'); syncDistros() }
    const data = await api(views[tab].path)
    if (id !== seq) return false
    items = data
    if (tab === 'wsl') { distros = data; syncDistros() }
    draw()
    return true
  } catch { return false } finally {
    if (loud) busy(-1)
    if (id === seq && !document.hidden) timer = setTimeout(refresh, 10000)
  }
}

async function show(name) {
  tab = name
  items = []
  closeMenu()
  $('#search').value = ''
  $('#data').replaceChildren()
  $('#tabs').replaceChildren(...Object.entries(views).map(([k, v]) => el('button', { type: 'button', role: 'menuitem', className: `btn ${k === name ? 'active' : ''}`, onclick: () => show(k) }, icon(v.icon), ' ' + v.title)))
  $('#tools').replaceChildren(views[name].form?.() || '')
  await refresh(true)
}

$('#refresh').append(icon('refresh'), ' Refresh')
$('#refresh').onclick = async () => { if (await refresh(true)) toast('Data diperbarui') }
$('#search').oninput = draw
document.addEventListener('visibilitychange', () => document.hidden ? clearTimeout(timer) : refresh())
show('wsl')
