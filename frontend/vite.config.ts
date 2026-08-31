import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import ui from '@nuxt/ui/vite'
import { uiIcons } from './src/ui-icons'

export default defineConfig({
  plugins: [
    vue(),
    ui({
      colorMode: false,
      router: false,
      icon: { clientBundle: { scan: true } },
      ui: { colors: { primary: 'teal', neutral: 'slate' }, icons: uiIcons },
      autoImport: {
        imports: [
          'vue',
          'pinia',
          '@vueuse/core',
          { '@/utils': ['formatDate', 'randomID', 'formatCron'] },
        ],
        dirs: ['./src/stores', './src/composables'],
        dts: 'src/auto-imports.d.ts',
      },
      components: { dirs: ['src/components', 'src/views'], dts: 'src/components.d.ts' },
    }),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
      '@services': fileURLToPath(new URL('./bindings/ybub/services', import.meta.url)),
      '@models': fileURLToPath(new URL('./bindings/ybub/models', import.meta.url)),
    },
  },
  server: { host: '127.0.0.1', strictPort: true },
  test: {
    environment: 'happy-dom',
    include: ['tests/**/*.test.ts'],
    restoreMocks: true,
  },
})
