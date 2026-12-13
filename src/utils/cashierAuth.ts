import { config } from '../config'
import { readJson, removeKey, writeJson } from './storage'

export type CashierLockSettings = {
  /** When false, Cashier opens without a password. */
  enabled: boolean
  /**
   * Salted SHA-256 of a cashier password set in Admin.
   * Null means Cashier still uses the Admin password.
   */
  passwordHash: string | null
  /** Increments on each publish. A higher revision wins; device clocks are not used. */
  revision: number
}

const CASHIER_SALT = 'lanzymart-cashier-v1'

const DEFAULT_LOCK: CashierLockSettings = {
  enabled: true,
  passwordHash: null,
  revision: 0,
}

async function sha256Hex(value: string): Promise<string> {
  const data = new TextEncoder().encode(value)
  const digest = await crypto.subtle.digest('SHA-256', data)
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}

function revisionOf(value: unknown): number {
  return typeof value === 'number' && Number.isFinite(value) && value >= 0 ? Math.floor(value) : 0
}

export function normalizeCashierLock(raw: Partial<CashierLockSettings> | null | undefined): CashierLockSettings {
  if (!raw || typeof raw !== 'object') return { ...DEFAULT_LOCK }
  return {
    enabled: raw.enabled !== false,
    passwordHash: typeof raw.passwordHash === 'string' && raw.passwordHash.length > 0 ? raw.passwordHash : null,
    revision: revisionOf(raw.revision),
  }
}

export function readCashierLock(): CashierLockSettings {
  return normalizeCashierLock(readJson<Partial<CashierLockSettings> | null>(config.storageKeys.cashierLock, null))
}

export function rememberCashierLock(settings: CashierLockSettings): void {
  writeJson(config.storageKeys.cashierLock, normalizeCashierLock(settings))
}

function cashierConfigUrl(): string {
  const base = import.meta.env.BASE_URL || '/'
  const prefix = base.endsWith('/') ? base : `${base}/`
  return `${prefix}cashier.json?t=${Date.now()}`
}

/** Remote cashier.json wins when it is at least as new as this device's copy. */
export async function loadSharedCashierLock(): Promise<CashierLockSettings> {
  let remote: CashierLockSettings | null = null
  try {
    const res = await fetch(cashierConfigUrl(), { cache: 'no-store' })
    if (res.ok) remote = normalizeCashierLock((await res.json()) as Partial<CashierLockSettings>)
  } catch {
    remote = null
  }

  const local = readCashierLock()
  if (!remote) return local
  if (remote.revision >= local.revision) {
    rememberCashierLock(remote)
    return remote
  }
  return local
}

export async function hashCashierPassword(password: string): Promise<string> {
  return sha256Hex(`${CASHIER_SALT}${password}`)
}

async function expectedCashierSessionToken(): Promise<string> {
  const custom = readCashierLock().passwordHash
  if (custom) return sha256Hex(`${custom}:${CASHIER_SALT}:cashier-session`)
  return sha256Hex(`${config.adminAuth.passwordHash}:${config.adminAuth.salt}:cashier-session`)
}

export async function verifyCashierPassword(password: string): Promise<boolean> {
  const custom = readCashierLock().passwordHash
  if (custom) {
    const hash = await hashCashierPassword(password)
    return hash === custom
  }
  const hash = await sha256Hex(`${config.adminAuth.salt}${password}`)
  return hash === config.adminAuth.passwordHash
}

export async function isCashierSessionValid(): Promise<boolean> {
  const saved = readJson<string | null>(config.storageKeys.cashierSession, null)
  if (!saved) return false
  return saved === (await expectedCashierSessionToken())
}

export async function persistCashierSession(password: string): Promise<void> {
  const ok = await verifyCashierPassword(password)
  if (!ok) return
  writeJson(config.storageKeys.cashierSession, await expectedCashierSessionToken())
}

export function clearCashierSession(): void {
  removeKey(config.storageKeys.cashierSession)
}
