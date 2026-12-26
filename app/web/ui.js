const $ = s => document.querySelector(s)
const el = (tag, props = {}, ...kids) => { const n = Object.assign(document.createElement(tag), props); n.append(...kids.filter(k => k != null)); return n }
const icon = name => { const i = el('span', { className: 'icon', ariaHidden: 'true' }); i.style.setProperty('--src', `url(img/icon/${name}.svg)`); return i }
const status = (text, kind) => el('span', { className: `status status-${kind}`, textContent: text })

function toast(message, type = 'success') {
  const node = el('div', { className: `toast text-bg-${type === 'success' ? 'success' : 'danger'} border-0`, role: 'alert' },
    el('div', { className: 'd-flex' }, el('div', { className: 'toast-body', textContent: message }), el('button', { type: 'button', className: 'btn-close btn-close-white me-2 m-auto', ariaLabel: 'Tutup' })))
  const t = new bootstrap.Toast(node)
  node.querySelector('button').onclick = () => t.hide()
  node.addEventListener('hidden.bs.toast', () => { t.dispose(); node.remove() })
  $('.toast-container').append(node)
  t.show()
}

let pending = 0
const busy = n => { pending += n; $('#loading').hidden = pending === 0 }

function ask(message) {
  return new Promise(done => {
    const node = $('#confirm'), modal = bootstrap.Modal.getOrCreateInstance(node)
    let yes = false
    node.querySelector('.modal-body').textContent = message
    $('#yes').onclick = () => { yes = true; modal.hide() }
    node.addEventListener('hidden.bs.modal', () => done(yes), { once: true })
    modal.show()
  })
}

const closeMenu = () => $('#menu').classList.remove('show')
function openMenu(x, y, actions) {
  const menu = $('#menu')
  if (!actions.length) return toast('Tidak ada aksi untuk data ini', 'error')
  menu.replaceChildren(...actions.map(([label, name, fn]) => el('button', { type: 'button', className: 'dropdown-item d-flex gap-2 align-items-center py-2', onclick: async () => { closeMenu(); try { await fn() } catch {} } }, icon(name), label)))
  menu.classList.add('show')
  menu.style.left = Math.max(8, Math.min(x, innerWidth - menu.offsetWidth - 8)) + 'px'
  menu.style.top = Math.max(8, Math.min(y, innerHeight - menu.offsetHeight - 8)) + 'px'
}
function bindMenu(node, actions) {
  node.ondblclick = node.oncontextmenu = e => { if (e.target.closest('button')) return; e.preventDefault(); openMenu(e.clientX, e.clientY, actions()) }
  return node
}
const more = actions => el('button', { type: 'button', className: 'btn btn-outline-primary btn-sm', ariaLabel: 'Menu aksi', onclick: e => { e.stopPropagation(); const r = e.currentTarget.getBoundingClientRect(); openMenu(r.left, r.bottom, actions()) } }, icon('more'))

document.addEventListener('click', e => { if (!e.target.closest('#menu')) closeMenu() })
document.addEventListener('keydown', e => { if (e.key === 'Escape') closeMenu() })
document.addEventListener('scroll', closeMenu, true)
