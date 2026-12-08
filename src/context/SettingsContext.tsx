import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import { config } from '../config'
import { translations, type TranslationKey } from '../i18n/translations'
import type { Language, Theme } from '../types'
import { readJson, writeJson } from '../utils/storage'

type SettingsContextValue = {
  language: Language
  theme: Theme
  setLanguage: (lang: Language) => void
  setTheme: (theme: Theme) => void
  toggleTheme: () => void
  toggleLanguage: () => void
  t: (key: TranslationKey) => string
  dir: 'ltr' | 'rtl'
}

const SettingsContext = createContext<SettingsContextValue | null>(null)

function detectInitialLanguage(): Language {
  const saved = readJson<Language | null>(config.storageKeys.language, null)
  if (saved === 'en' || saved === 'ar') return saved
  return navigator.language.toLowerCase().startsWith('ar') ? 'ar' : 'en'
}

function detectInitialTheme(): Theme {
  const saved = readJson<Theme | null>(config.storageKeys.theme, null)
  if (saved === 'light' || saved === 'dark') return saved
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function SettingsProvider({ children }: { children: ReactNode }) {
  const [language, setLanguageState] = useState<Language>(detectInitialLanguage)
  const [theme, setThemeState] = useState<Theme>(detectInitialTheme)

  useEffect(() => {
    document.documentElement.lang = language
    document.documentElement.dir = language === 'ar' ? 'rtl' : 'ltr'
    writeJson(config.storageKeys.language, language)
  }, [language])

  useEffect(() => {
    document.documentElement.dataset.theme = theme
    writeJson(config.storageKeys.theme, theme)
  }, [theme])

  const setLanguage = useCallback((lang: Language) => setLanguageState(lang), [])
  const setTheme = useCallback((next: Theme) => setThemeState(next), [])
  const toggleTheme = useCallback(
    () => setThemeState((prev) => (prev === 'light' ? 'dark' : 'light')),
    [],
  )
  const toggleLanguage = useCallback(
    () => setLanguageState((prev) => (prev === 'en' ? 'ar' : 'en')),
    [],
  )

  const t = useCallback(
    (key: TranslationKey) => translations[language][key] ?? translations.en[key],
    [language],
  )

  const value = useMemo(
    () => ({
      language,
      theme,
      setLanguage,
      setTheme,
      toggleTheme,
      toggleLanguage,
      t,
      dir: language === 'ar' ? ('rtl' as const) : ('ltr' as const),
    }),
    [language, theme, setLanguage, setTheme, toggleTheme, toggleLanguage, t],
  )

  return <SettingsContext.Provider value={value}>{children}</SettingsContext.Provider>
}

export function useSettings() {
  const ctx = useContext(SettingsContext)
  if (!ctx) throw new Error('useSettings must be used within SettingsProvider')
  return ctx
}
