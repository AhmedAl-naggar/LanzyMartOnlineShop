import { config } from '../config'
import { useSettings } from '../context/SettingsContext'
import { brandDisplayName } from '../utils/brand'
import { toWhatsAppDigits } from '../utils/phone'

export function StoreInfo() {
  const { t, language } = useSettings()
  const name = brandDisplayName(language)
  const phoneHref = `https://wa.me/${toWhatsAppDigits(config.whatsappNumber)}`

  return (
    <section className="store-info surface fade-up" aria-labelledby="store-info-title">
      <h2 id="store-info-title" className="store-info-title">
        ✨ {name} ✨
      </h2>
      <p>{t('storeLead')}</p>
      <p>{t('storeBody')}</p>
      <p className="store-signoff">{name}.</p>

      <div className="store-detail">
        <h3>📍 {t('storeAddressLabel')}</h3>
        <p>{t('storeAddress')}</p>
        <a href={config.store.mapsUrl} target="_blank" rel="noopener noreferrer">
          {t('storeOpenMap')}
        </a>
      </div>

      <div className="store-detail">
        <h3>📞 {t('storeWhatsappLabel')}</h3>
        <p>
          <a href={phoneHref} target="_blank" rel="noopener noreferrer">
            {config.whatsappNumber}
          </a>
        </p>
        <a href={config.store.whatsappChatUrl} target="_blank" rel="noopener noreferrer">
          {t('storeOpenChat')}
        </a>
      </div>

      <div className="store-detail">
        <h3>{t('storeFacebookLabel')}</h3>
        <p>{t('storeFacebookNote')}</p>
        <a href={config.store.facebookUrl} target="_blank" rel="noopener noreferrer">
          {config.store.facebookUrl}
        </a>
      </div>
    </section>
  )
}
