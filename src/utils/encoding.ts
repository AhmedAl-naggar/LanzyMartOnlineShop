/** Detect classic UTF-8-as-Latin-1 mojibake (common after bad CSV/Excel round-trips). */
export function looksLikeMojibake(value: string): boolean {
  if (!value) return false
  const hasArabic = /[\u0600-\u06FF]/.test(value)
  const hasFingerprint = /[ØÙÃÂ]/.test(value)
  return hasFingerprint && !hasArabic
}

/** Repair UTF-8 bytes that were decoded as Latin-1/Windows-1252. */
export function repairMojibake(value: string): string {
  if (!looksLikeMojibake(value)) return value

  let cur = value
  while (cur) {
    try {
      const bytes = Uint8Array.from(cur, (ch) => ch.charCodeAt(0))
      const repaired = new TextDecoder('utf-8', { fatal: true }).decode(bytes)
      return repaired
    } catch {
      cur = cur.slice(0, -1)
    }
  }
  return value
}

export function repairProductTextFields<T extends Record<string, unknown>>(row: T): T {
  const next = { ...row }
  for (const key of Object.keys(next)) {
    const val = next[key]
    if (typeof val === 'string') {
      ;(next as Record<string, unknown>)[key] = repairMojibake(val)
    }
  }
  return next
}

/**
 * Decode uploaded CSV/Excel-export bytes.
 * Tries UTF-8 first, then Windows-1256 (Arabic Excel), then Windows-1252.
 */
export function decodeCsvBytes(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer)
  const encodings = ['utf-8', 'windows-1256', 'windows-1252'] as const

  let best = ''
  let bestScore = -1

  for (const encoding of encodings) {
    try {
      const text = new TextDecoder(encoding, { fatal: encoding === 'utf-8' }).decode(bytes)
      const sample = text.slice(0, 8000)
      const arabic = (sample.match(/[\u0600-\u06FF]/g) || []).length
      const mojibake = (sample.match(/[ØÙÃÂ]/g) || []).length
      const score = arabic * 5 - mojibake * 3
      if (score > bestScore) {
        best = text
        bestScore = score
      }
    } catch {
      // try next encoding
    }
  }

  return repairMojibake(best || new TextDecoder('utf-8').decode(bytes))
}

/** UTF-8 safe Base64 for GitHub Contents API. */
export function utf8ToBase64(value: string): string {
  const bytes = new TextEncoder().encode(value)
  let binary = ''
  const chunk = 0x8000
  for (let i = 0; i < bytes.length; i += chunk) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunk))
  }
  return btoa(binary)
}
