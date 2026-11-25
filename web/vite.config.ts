import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// The dev server forwards API calls to tracker-service, so the browser only
// talks to one origin. In Docker Compose the target is set by TRACKER_URL.
const trackerUrl = process.env.TRACKER_URL ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    host: true,
    port: 5173,
    proxy: {
      '/api': trackerUrl,
      '/health': trackerUrl,
    },
  },
})
