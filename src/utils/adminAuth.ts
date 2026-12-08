import { config } from '../config'
import { readJson, removeKey, writeJson } from './storage'

async function sha256Hex(value: string): Promise<string> {
  const data = new TextEncoder().encode(value)
  const digest = await crypto.subtle.digest('SHA-256', data)
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}

export async function hashAdminPassword(password: string): Promise<string> {
  return sha256Hex(`${config.adminAuth.salt}${password}`)
}

export async function verifyAdminPassword(password: string): Promise<boolean> {
  const hash = await hashAdminPassword(password)
  return hash === config.adminAuth.passwordHash
}

export async function createAdminSessionToken(password: string): Promise<string> {
  const passwordHash = await hashAdminPassword(password)
  return sha256Hex(`${passwordHash}:${config.adminAuth.salt}:session`)
}

export async function expectedAdminSessionToken(): Promise<string> {
  return sha256Hex(`${config.adminAuth.passwordHash}:${config.adminAuth.salt}:session`)
}

export async function isAdminSessionValid(): Promise<boolean> {
  const saved = readJson<string | null>(config.storageKeys.adminSession, null)
  if (!saved) return false
  return saved === (await expectedAdminSessionToken())
}

export function clearAdminSession(): void {
  removeKey(config.storageKeys.adminSession)
}

export async function persistAdminSession(password: string): Promise<void> {
  writeJson(config.storageKeys.adminSession, await createAdminSessionToken(password))
}
