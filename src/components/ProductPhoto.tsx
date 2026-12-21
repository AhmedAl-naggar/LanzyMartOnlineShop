import { useProductImage } from '../context/ProductImagesContext'
import { useSettings } from '../context/SettingsContext'

type Props = {
  barcode: string
  alt: string
  size?: 'card' | 'detail'
}

export function ProductPhoto({ barcode, alt, size = 'card' }: Props) {
  const image = useProductImage(barcode)
  const { t } = useSettings()
  if (!image) return null

  const src = `${import.meta.env.BASE_URL}product-images/${image.file}`
  return (
    <figure className={size === 'detail' ? 'product-photo-detail' : 'product-photo-wrap'}>
      <img className={size === 'detail' ? 'product-photo-large' : 'product-photo'} src={src} alt={alt} />
      {size === 'detail' ? (
        <figcaption className="product-photo-credit">
          <a href={image.source} target="_blank" rel="noopener noreferrer">
            {t('imageCredit')}
          </a>
        </figcaption>
      ) : null}
    </figure>
  )
}
