export const $ = selector => document.querySelector(selector)
export function node(tag, text = '', cls = '') {
  const el = document.createElement(tag)
  el.className = cls
  // 参加者名は必ずテキストとして挿入する。
  el.textContent = text
  return el
}
export function button(label, fn, primary = false) {
  const b = node('button', label, primary ? 'primary' : '')
  b.onclick = fn
  return b
}
export function screen(cls, children, progress = '') {
  document.body.className = cls === 'home' ? 'home' : ''
  $('header').hidden = !progress
  $('#progress').textContent = progress
  const page = node('section', '', cls === 'panel' ? 'panel' : 'screen ' + (cls === 'home' ? '' : cls))
  page.append(...children)
  $('#app').replaceChildren(page)
}
export function list(pairs, name) {
  const box = node('div', '', 'list')
  if (!pairs.length) box.textContent = 'まだ発表はありません'
  pairs.forEach((p, i) => {
    const row = node('div', '', 'entry')
    row.append(node('b', String(i + 1).padStart(2, '0')), node('span', name(p.giverId)), node('b', '→'), node('strong', name(p.receiverId)))
    box.append(row)
  })
  return box
}
export function modal(title, content, yes, fn, mandatory = false) {
  const d = $('dialog')
  if (d.open) d.close()
  $('dialog h2').textContent = title
  $('#details').replaceChildren(content)
  const footer = $('dialog footer')
  footer.replaceChildren()
  if (!mandatory) footer.append(button(yes ? 'キャンセル' : '閉じる', () => d.close()))
  if (yes) footer.append(button(yes, () => {
    d.close();
    fn()
  }, true))
  d.oncancel = e => {
    if (mandatory) e.preventDefault()
  }
  d.showModal()
  footer.firstChild.focus()
}
export function register(names, count, back, check, warning = '') {
  const number = node('input');
  number.type = 'number';
  number.min = 2;
  number.max = 30;
  number.value = count;
  number.setAttribute('aria-label', '参加人数')
  const row = node('div', '', 'row'),
    error = node('div', warning, 'error'),
    fields = node('div', '', 'grid'),
    bulk = node('textarea')
  bulk.placeholder = '1行に1人ずつ入力';
  bulk.setAttribute('aria-label', '名前を一括入力')
  let many = false
  const individual = button('個別入力', () => switchTo(false)),
    paste = button('一括入力', () => switchTo(true))

  function resize() {
    count = Number(number.value)
    if (!Number.isInteger(count) || count < 2 || count > 30) {
      error.textContent = '2〜30人を指定してください。';
      return
    }
    error.textContent = ''
    if (many) return
    fields.replaceChildren()
    for (let i = 0; i < count; i++) {
      const label = node('label'),
        input = node('input')
      input.type = 'text';
      input.value = names[i] ?? '';
      input.placeholder = '名前';
      input.autocomplete = 'off'
      input.oninput = () => {
        names[i] = input.value;
        input.removeAttribute('aria-invalid')
      }
      label.append(node('b', String(i + 1).padStart(2, '0')), input);
      fields.append(label)
    }
  }

  function switchTo(next) {
    if (many && !next && names.length > count) {
      error.textContent = '行数が多いため、人数か入力内容を調整してください。';
      return
    }
    many = next;
    bulk.hidden = !many;
    fields.hidden = many
    individual.classList.toggle('selected', !many);
    paste.classList.toggle('selected', many)
    if (many) {
      bulk.value = names.join('\n');
      bulk.focus()
    } else resize()
  }
  bulk.oninput = () => {
    names = bulk.value.replace(/\r\n?/g, '\n').replace(/\n$/, '').split('\n');
    bulk.removeAttribute('aria-invalid')
  }
  number.oninput = resize

  function submit() {
    count = Number(number.value)
    if (!Number.isInteger(count) || count < 2 || count > 30) {
      error.textContent = '2〜30人を指定してください。';
      return
    }
    if (many && names.length !== count) {
      error.textContent = '入力は' + names.length + '行、指定人数は' + count + '人です。';
      return
    }
    const seen = new Set(),
      values = []
    let first
    for (let i = 0; i < count; i++) {
      const name = (names[i] ?? '').trim(),
        key = name.replace(/[A-Z]/g, c => c.toLowerCase())
      const reason = !name ? '名前を入力してください。' : [...name].length > 10 ? '10文字以内にしてください。' : seen.has(key) ? '名前が重複しています。' : ''
      const input = many ? bulk : fields.children[i]?.lastChild
      if (reason) {
        input?.setAttribute('aria-invalid', 'true');
        if (!first) {
          first = input;
          error.textContent = (i + 1) + '人目の' + reason
        }
      }
      seen.add(key);
      values.push(name)
    }
    if (first) {
      first.focus();
      return
    }
    check(values)
  }
  row.append('参加人数', number, '人', individual, paste)
  const footer = node('footer')
  footer.append(button('戻る', () => modal('入力を破棄しますか？', 'タイトルに戻ると入力が消えます。', '破棄する', back)), button('確認へ', submit, true))
  screen('panel', [node('h2', '参加者登録'), row, fields, bulk, error, footer])
  switchTo(false);
  error.textContent = warning
}
