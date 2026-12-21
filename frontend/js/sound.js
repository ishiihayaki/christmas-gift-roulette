let ctx, timer, muted = false,
  level = .38
export function unlock() {
  try {
    ctx ??= new AudioContext();
    ctx.resume().catch(() => {})
  } catch {}
}

function note(freq, len = .12) {
  if (!ctx || muted || !level) return
  try {
    const osc = ctx.createOscillator(),
      v = ctx.createGain()
    osc.frequency.value = freq;
    osc.type = 'sine';
    v.gain.value = level * .35
    v.gain.exponentialRampToValueAtTime(.0001, ctx.currentTime + len)
    osc.connect(v).connect(ctx.destination);
    osc.start();
    osc.stop(ctx.currentTime + len)
  } catch {}
}
export function spin() {
  timer = setInterval(() => note(1050, .09), 130)
}
export function stop() {
  clearInterval(timer)
}
export function ding() {
  note(880, .7)
}
export function win() {
  [523, 659, 784, 1047, 1319, 1568].forEach((f, i) => setTimeout(() => note(f, .8), i * 125))
}
export function volume(v) {
  level = v
}
export function toggle() {
  muted = !muted;
  return muted
}
