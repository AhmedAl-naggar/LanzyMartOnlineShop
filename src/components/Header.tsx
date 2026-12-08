import { Link } from 'react-router-dom'
import { config } from '../config'
import { useSettings } from '../context/SettingsContext'

export function Header() {
  const { language, theme, toggleLanguage, toggleTheme, t } = useSettings()

  return (
    <header className="app-header">
      <Link to="/" className="brand" aria-label={config.brandName}>
        <span className="brand-mark">{config.brandName}</span>
        <span className="brand-tag">{t('brandTagline')}</span>
      </Link>

      <div className="header-actions">
        <button
          type="button"
          className="lang-btn"
          onClick={toggleLanguage}
          aria-label={t('language')}
          title={t('language')}
        >
          {language === 'en' ? 'ع' : 'EN'}
        </button>
        <button
          type="button"
          className="icon-btn"
          onClick={toggleTheme}
          aria-label={theme === 'light' ? t('themeDark') : t('themeLight')}
          title={theme === 'light' ? t('themeDark') : t('themeLight')}
        >
          {theme === 'light' ? '◐' : '☀'}
        </button>
      </div>
    </header>
  )
}
