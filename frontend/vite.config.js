import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  base: './',
  plugins: [
    vue(),
    {
      name: 'wails-runtime',
      transformIndexHtml: {
        order: 'post',
        handler(html) {
          return html.replace('<!--wails-runtime-->', '<script type="module" src="/wails/runtime.js"></script>')
        }
      }
    }
  ],
  build: {
    outDir: 'dist',
    emptyOutDir: true
  }
})
