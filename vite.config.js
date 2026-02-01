import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    vueDevTools(),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
  },
  server: {
    port: 3000,           // 👈 指定端口
    strictPort: false,    // 端口被占用时自动换端口（true 表示不换，直接报错）
    host: false,          // 设为 '0.0.0.0' 可局域网访问（默认 localhost）
    open: false,          // 启动时是否自动打开浏览器
  }
})