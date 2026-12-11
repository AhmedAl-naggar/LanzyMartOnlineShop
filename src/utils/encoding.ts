/** Classic UTF-8-as-Latin-1 mojibake (ØÙÃÂ…). */
export function looksLikeLatin1Mojibake(value: string): boolean {
  if (!value) return false
  const hasArabic = /[\u0600-\u06FF]/.test(value)
  const hasFingerprint = /[ØÙÃÂ]/.test(value)
  return hasFingerprint && !hasArabic
}

/**
 * UTF-8 Arabic mis-decoded as Windows-1256 then saved as Unicode.
 * Looks "Arabic" but wrong: ط/ظ (UTF-8 leads D8/D9) mixed with Latin-1 /
 * CP1256 punctuation that never appears in real Arabic product names (§ µ „ ‡ …).
 */
export function looksLikeCp1256Mojibake(value: string): boolean {
  if (!value) return false
  const chars = value.replace(/\s+/g, '')
  if (chars.length < 2) return false
  const leadish = (chars.match(/[طظ]/g) || []).length
  // Trail-byte leftovers after UTF-8→CP1256: Latin-1 Supplement + common CP1256 punctuation.
  const trailish = (chars.match(/[\u0080-\u00FF\u0152\u0153\u0192\u02C6\u2013-\u203A\u2122]/g) || []).length
  if (leadish < 1 || trailish < 1) return false
  // Real Arabic (e.g. شطة) can contain ط without those Western trail glyphs.
  return leadish + trailish >= 3 && (leadish + trailish) / chars.length >= 0.35
}

function decodeBytesAsUtf8(bytes: number[]): string | null {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(Uint8Array.from(bytes))
  } catch {
    return null
  }
}

/** Repair UTF-8 bytes that were decoded as Latin-1/Windows-1252. */
export function repairLatin1Mojibake(value: string): string {
  if (!looksLikeLatin1Mojibake(value)) return value

  let cur = value
  while (cur) {
    const bytes = [...cur].map((ch) => ch.charCodeAt(0))
    if (bytes.some((b) => b > 255)) {
      cur = cur.slice(0, -1)
      continue
    }
    const repaired = decodeBytesAsUtf8(bytes)
    if (repaired != null) return repaired
    cur = cur.slice(0, -1)
  }
  return value
}

/** Repair UTF-8 bytes that were decoded as Windows-1256 (Arabic Excel/SSMS path). */
export function repairCp1256Mojibake(value: string): string {
  if (!looksLikeCp1256Mojibake(value)) return value

  // Map Unicode code points back through Windows-1256 single-byte values.
  // Browser TextEncoder can't encode cp1256; use a small lookup for the Arabic page.
  const bytes: number[] = []
  for (const ch of value) {
    const b = unicodeToCp1256Byte(ch)
    if (b == null) return value
    bytes.push(b)
  }

  let end = bytes.length
  while (end > 0) {
    const repaired = decodeBytesAsUtf8(bytes.slice(0, end))
    if (repaired != null && /[\u0600-\u06FF]/.test(repaired)) return repaired
    end -= 1
  }
  return value
}

/** Best-effort repair for any known CSV Arabic garble. */
export function repairMojibake(value: string): string {
  if (!value) return value
  const viaCp1256 = repairCp1256Mojibake(value)
  if (viaCp1256 !== value) return viaCp1256
  return repairLatin1Mojibake(value)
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
 * Handles UTF-8, UTF-16 (SSMS), Windows-1256 (Arabic Excel), Windows-1252.
 */
export function decodeCsvBytes(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer)

  // BOM shortcuts
  if (bytes.length >= 3 && bytes[0] === 0xef && bytes[1] === 0xbb && bytes[2] === 0xbf) {
    return repairMojibake(new TextDecoder('utf-8').decode(bytes.subarray(3)))
  }
  if (bytes.length >= 2 && bytes[0] === 0xff && bytes[1] === 0xfe) {
    return repairMojibake(new TextDecoder('utf-16le').decode(bytes.subarray(2)))
  }
  if (bytes.length >= 2 && bytes[0] === 0xfe && bytes[1] === 0xff) {
    return repairMojibake(new TextDecoder('utf-16be').decode(bytes.subarray(2)))
  }

  // UTF-16 LE without BOM (SSMS "Unicode" results-to-file): lots of 0x00 in odd positions
  if (looksLikeUtf16Le(bytes)) {
    return repairMojibake(new TextDecoder('utf-16le').decode(bytes))
  }

  const candidates: Array<{ encoding: string; fatal?: boolean }> = [
    { encoding: 'utf-8', fatal: true },
    { encoding: 'utf-8', fatal: false },
    { encoding: 'windows-1256' },
    { encoding: 'windows-1252' },
  ]

  let best = ''
  let bestScore = Number.NEGATIVE_INFINITY

  for (const { encoding, fatal } of candidates) {
    try {
      const text = new TextDecoder(encoding, { fatal: Boolean(fatal) }).decode(bytes)
      const repaired = repairMojibake(text)
      const score = scoreArabicText(repaired)
      if (score > bestScore) {
        best = repaired
        bestScore = score
      }
    } catch {
      // try next
    }
  }

  return best || repairMojibake(new TextDecoder('utf-8').decode(bytes))
}

function scoreArabicText(text: string): number {
  const sample = text.slice(0, 12000)
  const arabic = (sample.match(/[\u0600-\u06FF]/g) || []).length
  const latin1Mojibake = (sample.match(/[ØÙÃÂ]/g) || []).length
  const cp1256Trail = (sample.match(/[\u0080-\u00FF\u0152\u0153\u0192\u02C6\u2013-\u203A\u2122]/g) || []).length
  // Prefer real Arabic; penalize Latin-1 and CP1256 trail-byte fingerprints.
  return arabic * 5 - latin1Mojibake * 4 - cp1256Trail * 3
}

function looksLikeUtf16Le(bytes: Uint8Array): boolean {
  if (bytes.length < 8 || bytes.length % 2 !== 0) return false
  let zeros = 0
  const n = Math.min(bytes.length, 400)
  for (let i = 1; i < n; i += 2) {
    if (bytes[i] === 0) zeros++
  }
  return zeros / (n / 2) > 0.6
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

/**
 * Windows-1256 byte for a Unicode character, or null if not in that page.
 * Enough coverage for repairing UTF-8↔CP1256 Arabic mojibake.
 */
function unicodeToCp1256Byte(ch: string): number | null {
  const code = ch.charCodeAt(0)
  if (code < 0x80) return code

  // Windows-1256 map (selected; includes Arabic letters + punctuation used in mojibake)
  const map: Record<number, number> = {
    0x20ac: 0x80, // €
    0x067e: 0x81, // پ
    0x201a: 0x82,
    0x0192: 0x83,
    0x201e: 0x84,
    0x2026: 0x85,
    0x2020: 0x86,
    0x2021: 0x87,
    0x02c6: 0x88,
    0x2030: 0x89,
    0x0679: 0x8a,
    0x2039: 0x8b,
    0x0152: 0x8c,
    0x0686: 0x8d,
    0x0698: 0x8e,
    0x0688: 0x8f,
    0x06af: 0x90,
    0x2018: 0x91,
    0x2019: 0x92,
    0x201c: 0x93,
    0x201d: 0x94,
    0x2022: 0x95,
    0x2013: 0x96,
    0x2014: 0x97,
    0x06a9: 0x98,
    0x2122: 0x99,
    0x0691: 0x9a,
    0x203a: 0x9b,
    0x0153: 0x9c,
    0x200c: 0x9d,
    0x200d: 0x9e,
    0x06ba: 0x9f,
    0x00a0: 0xa0,
    0x060c: 0xa1,
    0x00a2: 0xa2,
    0x00a3: 0xa3,
    0x00a4: 0xa4,
    0x00a5: 0xa5,
    0x00a6: 0xa6,
    0x00a7: 0xa7,
    0x00a8: 0xa8,
    0x00a9: 0xa9,
    0x06be: 0xaa,
    0x00ab: 0xab,
    0x00ac: 0xac,
    0x00ad: 0xad,
    0x00ae: 0xae,
    0x00af: 0xaf,
    0x00b0: 0xb0,
    0x00b1: 0xb1,
    0x00b2: 0xb2,
    0x00b3: 0xb3,
    0x00b4: 0xb4,
    0x00b5: 0xb5,
    0x00b6: 0xb6,
    0x00b7: 0xb7,
    0x00b8: 0xb8,
    0x00b9: 0xb9,
    0x061b: 0xba,
    0x00bb: 0xbb,
    0x00bc: 0xbc,
    0x00bd: 0xbd,
    0x00be: 0xbe,
    0x061f: 0xbf,
    // Arabic letters 0xC0–0xFF in CP1256
    0x06c1: 0xc0,
    0x0621: 0xc1,
    0x0622: 0xc2,
    0x0623: 0xc3,
    0x0624: 0xc4,
    0x0625: 0xc5,
    0x0626: 0xc6,
    0x0627: 0xc7,
    0x0628: 0xc8,
    0x0629: 0xc9,
    0x062a: 0xca,
    0x062b: 0xcb,
    0x062c: 0xcc,
    0x062d: 0xcd,
    0x062e: 0xce,
    0x062f: 0xcf,
    0x0630: 0xd0,
    0x0631: 0xd1,
    0x0632: 0xd2,
    0x0633: 0xd3,
    0x0634: 0xd4,
    0x0635: 0xd5,
    0x0636: 0xd6,
    0x00d7: 0xd7,
    0x0637: 0xd8, // ط — UTF-8 lead 0xD8 when misdecoded
    0x0638: 0xd9, // ظ — UTF-8 lead 0xD9 when misdecoded
    0x0639: 0xda,
    0x063a: 0xdb,
    0x0640: 0xdc,
    0x0641: 0xdd,
    0x0642: 0xde,
    0x0643: 0xdf,
    0x00e0: 0xe0,
    0x0644: 0xe1,
    0x00e2: 0xe2,
    0x0645: 0xe3,
    0x0646: 0xe4,
    0x0647: 0xe5,
    0x0648: 0xe6,
    0x00e7: 0xe7,
    0x00e8: 0xe8,
    0x00e9: 0xe9,
    0x00ea: 0xea,
    0x00eb: 0xeb,
    0x0649: 0xec,
    0x064a: 0xed,
    0x00ee: 0xee,
    0x00ef: 0xef,
    0x064b: 0xf0,
    0x064c: 0xf1,
    0x064d: 0xf2,
    0x064e: 0xf3,
    0x00f4: 0xf4,
    0x064f: 0xf5,
    0x0650: 0xf6,
    0x00f7: 0xf7,
    0x0651: 0xf8,
    0x00f9: 0xf9,
    0x0652: 0xfa,
    0x00fb: 0xfb,
    0x00fc: 0xfc,
    0x200e: 0xfd,
    0x200f: 0xfe,
    0x06d2: 0xff,
  }

  return map[code] ?? null
}
