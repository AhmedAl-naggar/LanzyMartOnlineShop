#!/usr/bin/env node
import { createHash } from 'node:crypto'

const password = process.argv[2]
const salt = process.argv[3] || 'lanzymart-admin-v1'

if (!password) {
  console.error('Usage: node scripts/hash-admin-password.mjs "<password>" [salt]')
  process.exit(1)
}

const hash = createHash('sha256').update(`${salt}${password}`, 'utf8').digest('hex')
console.log(hash)
console.log(`\nPut this in src/config.ts:`)
console.log(`  adminAuth: { salt: '${salt}', passwordHash: '${hash}' },`)
