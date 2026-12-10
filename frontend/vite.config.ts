import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // En desarrollo, Vite reenvía las peticiones a /api al backend de Go.
    // Así el navegador ve un solo origen (localhost:5173) y no hay bloqueo por CORS.
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
