import {
  request
} from './api.js'
import {
  $,
  node,
  button,
  screen,
  list,
  modal,
  register
} from './ui.js'
import {
  wheel,
  delay
} from './roulette.js'
import * as sound from './sound.js'
import {
  celebrate
} from './confetti.js'

let state, phase = '',
  rotor, locked = false
const name = id => state.participants.find(p => p.id === id)?.name ?? '？'
const progress = () => '第 ' + (state.currentIndex + 1) + ' 回 / 全 ' + state.participants.length + ' 回'
const busy = v => {
  locked = v
  $('#app').inert = v
  $('#home').disabled = $('#history').disabled = v || phase === 'spin'
}
for (let i = 0; i < 110; i++) {
  const dot = node('i');
  dot.style.left = Math.random() * 100 + '%';
  dot.style.top = Math.random() * 78 + '%';
  dot.style.opacity = Math.random();
  $('#lights').append(dot)
}
$('#volume').oninput = e => sound.volume(e.target.value / 100)
$('#mute').onclick = e => {
  sound.unlock();
  e.target.textContent = sound.toggle() ? '音 OFF' : '音 ON'
}
$('#history').onclick = () => modal('抽選履歴', list(state.history, name))
$('#home').onclick = () => {
  if (!locked && phase !== 'spin') home()
}

function home() {
  phase = 'home'
  const buttons = []
  if (state.status !== 'IDLE') buttons.push(button(state.status === 'COMPLETED' ? '前回の結果' : 'つづきから', sync, true))
  const fresh = () => register([], 18, home, confirmNames)
  buttons.push(button('新しく始める', () => {
    if (state.status === 'IDLE') fresh()
    else modal('交換会をリセット', '現在の名簿と全結果を削除します。元に戻せません。', '削除して開始', () => change('reset', null, fresh))
  }, !buttons.length))
  screen('home', buttons)
}

function confirmNames(names) {
  const box = node('div', '', 'grid')
  names.forEach((n, i) => {
    const e = node('div', '', 'entry');
    e.append(node('b', String(i + 1).padStart(2, '0')), n);
    box.append(e)
  })
  const footer = node('footer')
  footer.append(button('修正する', () => register(names.slice(), names.length, home, confirmNames)), button('抽選開始', () => change('start', names, show), true))
  screen('panel', [node('h2', '参加者の確認'), node('p', names.length + '人　開始後は名簿を変更できません'), box, footer])
}

function show() {
  switch (state.status) {
    case 'IDLE':
      home();
      break
    case 'COMPLETED':
      phase = 'done';
      screen('panel', [node('h2', '交換結果'), list(state.history, name), button('タイトルへ', home, true)]);
      break
    case 'RESULT_CONFIRMED':
      result();
      break
    case 'READY':
      play()
  }
}

function play() {
  phase = 'ready'
  const box = node('div');
  box.id = 'wheel'
  const b = button('回転スタート', action, true);
  b.id = 'action';
  b.append(node('small', 'Space'))
  screen('play', [node('h1', name(state.currentGiverId) + ' さんから'), box, b], progress())
  try {
    rotor = wheel(box, state.candidateIds, name)
  } catch {
    rotor = null;
    box.textContent = '抽選結果を文字で発表します'
  }
}

function action() {
  if (locked || $('dialog').open) return
  sound.unlock()
  if (phase === 'ready') {
    phase = 'spin';
    busy(false);
    rotor?.start();
    sound.spin()
    $('#action').replaceChildren('STOP', node('small', 'Space'))
  } else if (phase === 'spin') {
    $('#action').textContent = '結果を確認中…'
    change('draw', null, reveal)
  } else if (phase === 'result') change('advance', null, show)
}
async function reveal() {
  try {
    await rotor?.stop(state.currentReceiverId);
    sound.ding();
    await delay(900)
  } catch {} finally {
    sound.stop()
  }
  result()
  try {
    sound.win();
    celebrate()
  } catch {}
  await delay(2900)
}

function result() {
  phase = 'result'
  const match = node('div', '', 'match')
  for (const [id, from] of [
      [state.currentGiverId, true],
      [state.currentReceiverId, false]
    ]) {
    const part = node('div'),
      title = node('strong', name(id), from ? '' : 'winner')
    title.style.fontSize = 'min(' + Math.min(8, 39 / [...name(id)].length) + 'vw,12vh)'
    part.append(title, node('br'), node('span', from ? 'さんから' : 'さんへ'))
    match.append(part)
    if (from) match.append(node('b', '→'))
  }
  const last = state.currentIndex + 1 === state.participants.length
  const b = button(last ? '全結果を見る' : '次の抽選へ', action, true);
  b.append(node('small', '受け渡し完了　/　Space'))
  screen('result', [node('div', '🎁', 'gift'), match, node('p', 'プレゼントを渡したら、下のボタンを押してください'), b], progress())
}

function halt(message) {
  rotor?.cancel();
  sound.stop();
  busy(true)
  modal('進行を一時停止', message + '\nサーバーと保存状態を確認してから再取得してください。', '状態を再取得', sync, true)
}
async function sync() {
  busy(true)
  try {
    state = await request();
    show();
    busy(false)
  } catch {
    halt('現在の状態を取得できません。')
  }
}
// 送信直前から演出完了まで進行を止め、同じ操作を重ねない。
async function change(op, names, success) {
  if (locked) return
  busy(true)
  try {
    if (op === 'reset') state = await request('DELETE', '?sessionId=' + encodeURIComponent(state.sessionId))
    else if (op === 'start') state = await request('POST', '', {
      participants: names
    })
    else state = await request('POST', '/' + op, {
      sessionId: state.sessionId,
      currentIndex: state.currentIndex
    })
    await success();
    busy(false)
  } catch (e) {
    sound.stop();
    rotor?.cancel()
    if (names && (e.status === 422 || e.code === 'GENERATION_FAILED')) {
      register(names.slice(), names.length, home, confirmNames, e.message);
      busy(false)
    } else if (e.code === 'STORAGE_ERROR') halt(e.message)
    else {
      await sync()
      if (!locked) {
        if (names && state.status === 'IDLE') register(names.slice(), names.length, home, confirmNames)
        modal('進行状況を再確認しました', '操作を再送せず、保存された状態を表示しています。受け渡し状況を確認してください。')
      }
    }
  }
}
document.addEventListener('keydown', e => {
  if (e.code !== 'Space' || $('header').hidden || $('dialog').open || e.target.matches('input,textarea')) return
  e.preventDefault()
  if (!e.repeat) action()
})
sync()
