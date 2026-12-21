import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'

type ImageRecord = {
  file: string
  source: string
}

type ProductImagesValue = {
  imageFor: (barcode: string) => ImageRecord | null
}

const ProductImagesContext = createContext<ProductImagesValue | null>(null)

export function ProductImagesProvider({ children }: { children: ReactNode }) {
  const [images, setImages] = useState<Record<string, ImageRecord>>({})

  useEffect(() => {
    let cancelled = false
    fetch(`${import.meta.env.BASE_URL}product-images/index.json`)
      .then(async (response) => {
        if (!response.ok) return {}
        return (await response.json()) as Record<string, ImageRecord>
      })
      .then((data) => {
        if (!cancelled) setImages(data)
      })
      .catch(() => {
        if (!cancelled) setImages({})
      })
    return () => {
      cancelled = true
    }
  }, [])

  const value = useMemo<ProductImagesValue>(
    () => ({
      imageFor: (barcode: string) => images[barcode.trim()] ?? null,
    }),
    [images],
  )

  return <ProductImagesContext.Provider value={value}>{children}</ProductImagesContext.Provider>
}

export function useProductImage(barcode: string): ImageRecord | null {
  const ctx = useContext(ProductImagesContext)
  if (!ctx) return null
  return ctx.imageFor(barcode)
}
