const ns = 'http://www.w3.org/2000/svg'

function svg(tag, attrs, parent) {
  const e = document.createElementNS(ns, tag)
  for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v)
  parent.append(e)
  return e
}

function point(a, r) {
  return [500 + r * Math.sin(a * Math.PI / 180), 500 - r * Math.cos(a * Math.PI / 180)]
}
export const delay = ms => new Promise(resolve => setTimeout(resolve, ms))
export function wheel(box, ids, name) {
  const root = svg('svg', {
    viewBox: '0 0 1000 1000'
  }, box)
  const circle = (parent, r, fill, stroke = 'none', w = 0) => svg('circle', {
    cx: 500,
    cy: 500,
    r,
    fill,
    stroke,
    'stroke-width': w
  }, parent)
  circle(root, 494, '#e99520', '#fff2ad', 8)
  for (let i = 0; i < 36; i++) {
    const [cx, cy] = point(i * 10, 475)
    svg('circle', {
      cx,
      cy,
      r: 12,
      fill: '#fffbe0',
      style: 'filter:drop-shadow(0 0 8px white)'
    }, root)
  }
  const rotor = svg('g', {}, root)
  const n = ids.length,
    step = 360 / n
  ids.forEach((id, k) => {
    const mid = step * (k + .5),
      color = n%2 && k===n-1 ? '#83417b' : k % 2 ? '#007665' : '#cb1238'
    if (n === 1) circle(rotor, 453, color)
    else svg('path', {
      d: 'M500 500 L' + point(k * step, 453) + ' A453 453 0 0 1 ' + point((k + 1) * step, 453) + ' Z',
      fill: color,
      stroke: '#ffde83',
      'stroke-width': 3
    }, rotor)
    const label = name(id)
    const angle = n < 5 ? 0 : mid + (mid > 180 ? 90 : -90)
    const [x, y] = point(mid, n < 5 ? 280 : 292)
    const size = Math.min(91, Math.max(820, 1560 - 100 * [...label].length) / n, (n < 5 ? 345 : 302) / [...label].length)
    const text = svg('text', {
      x,
      y,
      transform: 'rotate(' + angle + ' ' + x + ' ' + y + ')',
      'text-anchor': 'middle',
      'dominant-baseline': 'central',
      fill: 'white',
      'font-size': size,
      'font-weight': 900
    }, rotor)
    text.textContent = label
    if (text.getComputedTextLength() > 305) {
      text.setAttribute('textLength', 305);
      text.setAttribute('lengthAdjust', 'spacingAndGlyphs')
    }
  })
  circle(root, 114, '#8e1532', '#ffd37a', 10)
  svg('text', {
    x: 500,
    y: 536,
    'font-size': 111,
    'text-anchor': 'middle'
  }, root).textContent = '🎁'
  let frame, angle = 0
  const rotate = a => {
    angle = a;
    rotor.setAttribute('transform', 'rotate(' + a + ' 500 500)')
  }
  return {
    start() {
      const start = performance.now()

      function spin(now) {
        rotate((now - start) * .56 % 360);
        frame = requestAnimationFrame(spin)
      }
      frame = requestAnimationFrame(spin)
    },
    cancel() {
      cancelAnimationFrame(frame)
    },
    async stop(id) {
      cancelAnimationFrame(frame)
      const index = ids.indexOf(id)
      if (index < 0) throw Error('候補にない結果です')
      // 区画の中央を12時に合わせる。余分に1周してから停止する。
      const target = -(index + .5) * step
      const from = angle,
        delta = 360 + ((target - from) % 360 + 360) % 360
      const start = performance.now()
      const tick = now => {
        const t = Math.min(1, Math.max(0, (now - start) / 3000));
        rotate(from + delta * (1 - (1 - t) ** 3));
        if (t < 1) frame = requestAnimationFrame(tick)
      }
      frame = requestAnimationFrame(tick)
      await delay(3000);
      cancelAnimationFrame(frame);
      rotate(target);
      box.classList.add('flash')
    }
  }
}
