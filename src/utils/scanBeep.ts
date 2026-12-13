let audioCtx: AudioContext | null = null

function audioContext(): AudioContext | null {
  const Ctx =
    window.AudioContext ||
    (window as Window & { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!Ctx) return null
  if (!audioCtx) audioCtx = new Ctx()
  return audioCtx
}

/** Call from the scan-button click so later beeps are allowed to play. */
export function primeScanBeep(): void {
  const ctx = audioContext()
  if (ctx?.state === 'suspended') void ctx.resume()
}

function tone(ctx: AudioContext): void {
  const now = ctx.currentTime
  const osc = ctx.createOscillator()
  const gain = ctx.createGain()
  osc.type = 'square'
  osc.frequency.value = 1760
  gain.gain.setValueAtTime(0.0001, now)
  gain.gain.exponentialRampToValueAtTime(0.07, now + 0.012)
  gain.gain.exponentialRampToValueAtTime(0.0001, now + 0.09)
  osc.connect(gain)
  gain.connect(ctx.destination)
  osc.start(now)
  osc.stop(now + 0.1)
  osc.onended = () => {
    osc.disconnect()
    gain.disconnect()
  }
}

/** Short scanner beep after a barcode matches a product. */
export function playScanBeep(): void {
  const ctx = audioContext()
  if (!ctx) return
  if (ctx.state === 'suspended') {
    void ctx.resume().then(() => tone(ctx))
    return
  }
  tone(ctx)
}
