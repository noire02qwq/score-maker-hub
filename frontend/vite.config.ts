import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

const devPort = Number(process.env.VITE_DEV_PORT || 5175)
const devApi = process.env.VITE_DEV_API || 'http://127.0.0.1:24000'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: devPort,
    host: '127.0.0.1',
    proxy: {
      '/api': {
        target: devApi,
        changeOrigin: true,
      },
    },
  },
})
