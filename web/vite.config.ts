import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
// The same function as Vite's, which also knows about the "test" settings.
import { defineConfig } from 'vitest/config'

// The dev server forwards API calls to tracker-service, so the browser only
// talks to one origin. In Docker Compose the target is set by TRACKER_URL.
const trackerUrl = process.env.TRACKER_URL ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    host: true,
    port: 5173,
    // Docker on Windows does not tell the container when a file changes, so Docker
    // Compose asks Vite to check for changes itself.
    watch: process.env.WATCH_POLLING ? { usePolling: true, interval: 300 } : undefined,
    proxy: {
      '/api': trackerUrl,
      '/health': trackerUrl,
    },
  },
  test: {
    // jsdom imitates a browser's page inside Node.
    environment: 'jsdom',
    setupFiles: './src/test/setup.ts',
    // Put back anything a test replaced, such as fetch.
    unstubGlobals: true,
    // The same for environment variables, such as the time zone.
    unstubEnvs: true,
  },
})
