import { config } from '../config'
import type { Language } from '../types'

export const brandAsset = (path: string) =>
  `${import.meta.env.BASE_URL}${path.replace(/^\//, '')}`

export function brandDisplayName(language: Language): string {
  return language === 'ar' ? config.brandNameAr : config.brandName
}