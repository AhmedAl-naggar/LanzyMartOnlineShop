import { useState } from 'react'
import { useSettings } from '../context/SettingsContext'
import { adjustQuantity, formatQuantity, parseQuantity } from '../utils/quantity'

type Props = {
  quantity: number
  weighted: boolean
  onChange: (quantity: number) => void
}

export function QuantityControl({ quantity, weighted, onChange }: Props) {
  const { t } = useSettings()
  const [draft, setDraft] = useState<string | null>(null)

  const shown = draft ?? formatQuantity(quantity)

  const commit = (raw: string) => {
    const parsed = parseQuantity(raw, weighted)
    setDraft(null)
    if (parsed == null) return
    onChange(parsed)
  }

  const current = () => {
    if (draft != null) {
      const parsed = parseQuantity(draft, weighted)
      if (parsed != null) return parsed
    }
    return quantity
  }

  return (
    <div className="qty-controls">
      <button
        type="button"
        onClick={() => {
          setDraft(null)
          onChange(adjustQuantity(current(), -1, weighted))
        }}
        aria-label={weighted ? t('weightQty') : t('quantity')}
      >
        −
      </button>
      {weighted ? (
        <input
          className="qty-input"
          dir="ltr"
          inputMode="decimal"
          aria-label={t('weightQty')}
          value={shown}
          onChange={(event) => setDraft(event.target.value)}
          onBlur={() => commit(shown)}
          onKeyDown={(event) => {
            if (event.key === 'Enter') {
              event.preventDefault()
              commit(shown)
            }
          }}
        />
      ) : (
        <span>{formatQuantity(quantity)}</span>
      )}
      <button
        type="button"
        onClick={() => {
          setDraft(null)
          onChange(adjustQuantity(current(), 1, weighted))
        }}
        aria-label={weighted ? t('weightQty') : t('quantity')}
      >
        +
      </button>
    </div>
  )
}
