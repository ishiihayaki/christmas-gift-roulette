export function celebrate() {
  const c = document.querySelector('canvas'),
    ctx = c.getContext('2d')
  if (!ctx) return
  c.width = innerWidth;
  c.height = innerHeight
  const pieces = Array.from({
    length: 220
  }, () => [Math.random() * c.width, Math.random() * -c.height, Math.random() * 4, Math.random() * 6])
  const colors = ['#ff5770', '#ffdc63', '#fff', '#4beed9']
  const start = performance.now()

  function frame(now) {
    const t = (now - start) / 1000
    ctx.clearRect(0, 0, c.width, c.height)
    if (t >= 3) return
    pieces.forEach(([x, y, v, a], i) => {
      ctx.save();
      ctx.translate(x + 60 * Math.sin(a + 3 * t), y + c.height * t * (.72 + v / 9));
      ctx.rotate(a + t * 6)
      ctx.fillStyle = colors[i % 4];
      ctx.fillRect(0, 0, 9, 17 * Math.cos(a + t * 8));
      ctx.restore()
    })
    requestAnimationFrame(frame)
  }
  requestAnimationFrame(frame)
}
