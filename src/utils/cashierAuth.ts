import { config } from '../config'
import { readJson, removeKey, writeJson } from './storage'

export type CashierLockSettings = {
  /** When false, Cashier opens without a password on this device. */
  enabled: boolean
  /**
   * Salted SHA-256 of a cashier password set in Admin.
   * Null means Cashier still uses the Admin password.
   */
  passwordHash: string | null
}

const CASHIER_SALT = 'lanzymart-cashier-v1'

const DEFAULT_LOCK: CashierLockSettings = {
  enabled: true,
  passwordHash: null,
}

async function sha256Hex(value: string): Promise<string> {
  const data = new TextEncoder().encode(value)
  const digest = await crypto.subtle.digest('SHA-256', data)
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}

export function readCashierLock(): CashierLockSettings {
  const saved = readJson<Partial<CashierLockSettings> | null>(config.storageKeys.cashierLock, null)
  if (!saved || typeof saved !== 'object') return { ...DEFAULT_LOCK }
  return {
    enabled: saved.enabled !== false,
    passwordHash: typeof saved.passwordHash === 'string' && saved.passwordHash.length > 0 ? saved.passwordHash : null,
  }
}

function writeLock(next: CashierLockSettings): void {
  writeJson(config.storageKeys.cashierLock, next)
}

export function setCashierPasswordRequired(enabled: boolean): void {
  writeLock({ ...readCashierLock(), enabled })
}

export async function setCashierPassword(password: string): Promise<void> {
  const passwordHash = await sha256Hex(`${CASHIER_SALT}${password}`)
  writeLock({ ...readCashierLock(), passwordHash })
  clearCashierSession()
}

async function expectedCashierSessionToken(): Promise<string> {
  const custom = readCashierLock().passwordHash
  if (custom) return sha256Hex(`${custom}:${CASHIER_SALT}:cashier-session`)
  return sha256Hex(`${config.adminAuth.passwordHash}:${config.adminAuth.salt}:cashier-session`)
}

export async function verifyCashierPassword(password: string): Promise<boolean> {
  const custom = readCashierLock().passwordHash
  if (custom) {
    const hash = await sha256Hex(`${CASHIER_SALT}${password}`)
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
