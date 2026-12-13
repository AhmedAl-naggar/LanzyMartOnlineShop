import { config } from '../config'
import type { Product } from '../types'
import type { CashierLockSettings } from './cashierAuth'
import { productsToCsv } from './csvCatalog'
import { utf8ToBase64 } from './encoding'

type GitHubContentResponse = {
  sha?: string
  message?: string
}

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
    throw new Error(body.message || `GitHub write failed (${res.status})`)
  }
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

/** Publish the cashier password switch so every device reads the same file after Pages redeploys. */
export async function publishCashierLockToGitHub(settings: CashierLockSettings, token: string): Promise<void> {
  const trimmed = token.trim()
  if (!trimmed) throw new Error('missing-token')

  const body = `${JSON.stringify(
    {
      enabled: settings.enabled,
      passwordHash: settings.passwordHash,
      updatedAt: settings.updatedAt,
    },
    null,
    2,
  )}\n`
  const stamp = new Date().toISOString().slice(0, 19).replace('T', ' ')
  const sha = await getFileSha(config.catalogSync.cashierJsonPath, trimmed)
  await putFile(
    config.catalogSync.cashierJsonPath,
    body,
    `chore: sync cashier settings from admin (${stamp})`,
    trimmed,
    sha,
  )
}
