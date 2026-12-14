import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// A separate config from vite.config.ts: the Tailwind Vite plugin has
// nothing to do during a jsdom test run and only slows it down, so it is
// deliberately left out here.
export default defineConfig({
  plugins: [react()],
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    css: false,
  },
})
