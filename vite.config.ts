import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Dev uses `/`. Production defaults to `/LanzyMartOnlineShop/` for GitHub Pages.
// Override with VITE_BASE=/YourRepoName/
const base =
  process.env.VITE_BASE ||
  (process.env.NODE_ENV === 'production' ? '/LanzyMartOnlineShop/' : '/')

export default defineConfig({
  plugins: [react()],
  base,
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          scanner: ['html5-qrcode'],
        },
      },
    },
  },
})
