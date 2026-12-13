import { config } from '../config'
import type { Product } from '../types'
import { normalizeCashierLock, type CashierLockSettings } from './cashierAuth'
import { productsToCsv } from './csvCatalog'
import { utf8ToBase64 } from './encoding'

type GitHubContentResponse = {
  sha?: string
  content?: string
  message?: string
}

type GitHubStatusError = Error & { status?: number }

export type CashierLockChange = { enabled: boolean } | { passwordHash: string }

function contentsUrl(path: string, query = ''): string {
  const { owner, repo } = config.catalogSync
  const encodedPath = path
    .split('/')
    .map(encodeURIComponent)
    .join('/')
  return `https://api.github.com/repos/${owner}/${repo}/contents/${encodedPath}${query}`
}

async function getFileSha(path: string, token: string): Promise<string | undefined> {
  const { branch } = config.catalogSync
  const url = contentsUrl(path, `?ref=${encodeURIComponent(branch)}`)
  const res = await fetch(url, {
    headers: {
      Accept: 'application/vnd.github+json',
      Authorization: `Bearer ${token}`,
      'X-GitHub-Api-Version': '2022-11-28',
    },
  })

  if (res.status === 404) return undefined
  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as GitHubContentResponse
    throw new Error(body.message || `GitHub read failed (${res.status})`)
  }

  const body = (await res.json()) as GitHubContentResponse
  return body.sha
}

async function putFile(path: string, content: string, message: string, token: string, sha?: string): Promise<void> {
  const { branch } = config.catalogSync
  const url = contentsUrl(path)

  const res = await fetch(url, {
    method: 'PUT',
    headers: {
      Accept: 'application/vnd.github+json',
      Authorization: `Bearer ${token}`,
      'Content-Type': 'application/json',
      'X-GitHub-Api-Version': '2022-11-28',
    },
    body: JSON.stringify({
      message,
      content: utf8ToBase64(content),
      branch,
      ...(sha ? { sha } : {}),
    }),
  })

  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as GitHubContentResponse
    const error = new Error(body.message || `GitHub write failed (${res.status})`) as GitHubStatusError
    error.status = res.status
    throw error
  }
}

function decodeGitHubText(content: string): string {
  const binary = atob(content.replace(/\s/g, ''))
  const bytes = Uint8Array.from(binary, (char) => char.charCodeAt(0))
  return new TextDecoder().decode(bytes)
}

async function readCashierFile(
  token: string,
): Promise<{ sha?: string; settings: CashierLockSettings }> {
  const { branch } = config.catalogSync
  const url = contentsUrl(config.catalogSync.cashierJsonPath, `?ref=${encodeURIComponent(branch)}`)
  const res = await fetch(url, {
    headers: {
      Accept: 'application/vnd.github+json',
      Authorization: `Bearer ${token}`,
      'X-GitHub-Api-Version': '2022-11-28',
    },
  })

  if (res.status === 404) {
    return { settings: { enabled: true, passwordHash: null, revision: 0 } }
  }
  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as GitHubContentResponse
    throw new Error(body.message || `GitHub read failed (${res.status})`)
  }

  const body = (await res.json()) as GitHubContentResponse
  if (!body.content) throw new Error('GitHub cashier file was empty')
  let parsed: Partial<CashierLockSettings>
  try {
    parsed = JSON.parse(decodeGitHubText(body.content)) as Partial<CashierLockSettings>
  } catch {
    throw new Error('GitHub cashier file could not be read')
  }
  return { sha: body.sha, settings: normalizeCashierLock(parsed) }
}

/** Publish the current catalog to the repo CSV + products.json so every device picks it up after Pages redeploys. */
export async function publishCatalogToGitHub(products: Product[], token: string): Promise<void> {
  const trimmed = token.trim()
  if (!trimmed) throw new Error('missing-token')

  const csv = productsToCsv(products)
  const json = `${JSON.stringify(products)}\n`
  const stamp = new Date().toISOString().slice(0, 19).replace('T', ' ')

  const csvSha = await getFileSha(config.catalogSync.csvPath, trimmed)
  const jsonSha = await getFileSha(config.catalogSync.productsJsonPath, trimmed)

  await putFile(
    config.catalogSync.csvPath,
    csv,
    `chore: sync product catalog from admin (${stamp})`,
    trimmed,
    csvSha,
  )
  await putFile(
    config.catalogSync.productsJsonPath,
    json,
    `chore: sync products.json from admin (${stamp})`,
    trimmed,
    jsonSha,
  )
}

/**
 * Publish one cashier change on top of the file currently in GitHub.
 * The other field is kept from that file, and revision increments by one.
 * A 409 from a concurrent publish is retried against the new file.
 */
export async function publishCashierChange(change: CashierLockChange, token: string): Promise<CashierLockSettings> {
  const trimmed = token.trim()
  if (!trimmed) throw new Error('missing-token')

  let lastError: unknown
  for (let attempt = 0; attempt < 3; attempt++) {
    const current = await readCashierFile(trimmed)
    const next: CashierLockSettings = {
      enabled: 'enabled' in change ? change.enabled : current.settings.enabled,
      passwordHash: 'passwordHash' in change ? change.passwordHash : current.settings.passwordHash,
      revision: current.settings.revision + 1,
    }
    const body = `${JSON.stringify(next, null, 2)}\n`
    const stamp = new Date().toISOString().slice(0, 19).replace('T', ' ')
    try {
      await putFile(
        config.catalogSync.cashierJsonPath,
        body,
        `chore: sync cashier settings from admin (${stamp})`,
        trimmed,
        current.sha,
      )
      return next
    } catch (error) {
      lastError = error
      const status = error instanceof Error ? (error as GitHubStatusError).status : undefined
      if (status === 409 && attempt < 2) continue
      throw error
    }
  }
  throw lastError instanceof Error ? lastError : new Error('GitHub write failed (409)')
}
