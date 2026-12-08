import { Link } from 'react-router-dom'
import { useSettings } from '../context/SettingsContext'
import { brandAsset, brandDisplayName } from '../utils/brand'

export function Header() {
  const { language, theme, toggleLanguage, toggleTheme, t } = useSettings()
  const name = brandDisplayName(language)

  return (
    <header className="app-header">
      <Link to="/" className="brand" aria-label={name}>
        <img
          className="brand-logo"
          src={brandAsset('brand/logo-icon.png')}
          width={40}
          height={40}
          alt=""
          decoding="async"
        />
        <span className="brand-text">
          <span className="brand-mark">{name}</span>
          <span className="brand-tag">{t('brandTagline')}</span>
        </span>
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