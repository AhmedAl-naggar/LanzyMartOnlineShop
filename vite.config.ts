import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Default `/` works for local preview and most hosts.
// GitHub Actions sets VITE_BASE=/${{ github.event.repository.name }}/ for project Pages.
const base = process.env.VITE_BASE || '/'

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
