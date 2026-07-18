import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Build output goes straight into the Go embed directory so `go build`
// picks it up; in dev, /api is proxied to a locally running potf-server.
export default defineConfig({
  plugins: [react()],
  build: {
    outDir: '../internal/ui/dist',
    emptyOutDir: true,
  },
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
