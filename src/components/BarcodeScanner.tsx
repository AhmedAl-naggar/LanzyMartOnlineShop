import { Html5Qrcode, Html5QrcodeSupportedFormats } from 'html5-qrcode'
import { useEffect, useRef, useState } from 'react'
import { useSettings } from '../context/SettingsContext'

type Props = {
  onScan: (code: string) => void
  onClose: () => void
  /** Keep the camera open and emit another scan after a short pause (cashier batch). */
  continuous?: boolean
}

const READER_ID = 'barcode-reader'

export function BarcodeScanner({ onScan, onClose, continuous = false }: Props) {
  const { t } = useSettings()
  const scannerRef = useRef<Html5Qrcode | null>(null)
  const handledRef = useRef(false)
  const lastCodeRef = useRef('')
  const lastAtRef = useRef(0)
  const onScanRef = useRef(onScan)
  onScanRef.current = onScan
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    handledRef.current = false
    const scanner = new Html5Qrcode(READER_ID, {
      formatsToSupport: [
        Html5QrcodeSupportedFormats.EAN_13,
        Html5QrcodeSupportedFormats.EAN_8,
        Html5QrcodeSupportedFormats.UPC_A,
        Html5QrcodeSupportedFormats.UPC_E,
        Html5QrcodeSupportedFormats.CODE_128,
        Html5QrcodeSupportedFormats.CODE_39,
        Html5QrcodeSupportedFormats.QR_CODE,
      ],
      verbose: false,
    })
    scannerRef.current = scanner

    const start = async () => {
      try {
        await scanner.start(
          { facingMode: 'environment' },
          { fps: 10, qrbox: { width: 260, height: 160 }, aspectRatio: 1.777 },
          (decodedText) => {
            const now = Date.now()
            if (continuous) {
              // Same code still in frame: refresh the timestamp and do not add again.
              // A new count happens only after the code has left the camera (~600ms).
              if (decodedText === lastCodeRef.current && now - lastAtRef.current < 600) {
                lastAtRef.current = now
                return
              }
              lastCodeRef.current = decodedText
              lastAtRef.current = now
              onScanRef.current(decodedText)
              return
            }
            if (handledRef.current) return
            handledRef.current = true
            onScanRef.current(decodedText)
          },
          () => undefined,
        )
      } catch {
        setError(t('cameraPermission'))
      }
    }

    void start()

    return () => {
      const current = scannerRef.current
      scannerRef.current = null
      if (!current) return

      const cleanup = async () => {
        try {
          if (current.isScanning) {
            await current.stop()
          }
          await Promise.resolve(current.clear())
        } catch {
          // Camera may already be released
        }
      }

      void cleanup()
    }
  }, [continuous, t])

  return (
    <div className="scanner-panel fade-up">
      <div className="modal-header">
        <strong>{t('scanBarcode')}</strong>
        <button type="button" className="btn btn-ghost" onClick={onClose}>
          {t('stopScan')}
        </button>
      </div>
      <div id={READER_ID} />
      {error ? <p className="field-error">{error}</p> : <p className="scanner-hint">{t('scanningHint')}</p>}
    </div>
  )
}
