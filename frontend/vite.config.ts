import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import ui from '@nuxt/ui/vite'
import { uiIcons } from './src/ui-icons.ts'

export default defineConfig({
  plugins: [
    vue(),
    ui({
      colorMode: false,
      router: false,
      icon: { clientBundle: { scan: true } },
      theme: { colors: ['primary', 'success', 'info', 'warning', 'error'] },
      ui: {
        colors: { primary: 'emerald', neutral: 'zinc' },
        icons: uiIcons,
        input: { variants: { variant: { outline: 'not-dark:bg-muted' } } },
        select: { variants: { variant: { outline: 'not-dark:bg-muted' } } },
        button: {
          compoundVariants: [
            {
              color: 'primary',
              variant: 'solid',
              class:
                'bg-action text-white outline-primary hover:bg-action-hover active:bg-action-hover disabled:bg-action aria-disabled:bg-action',
            },
          ],
        },
      },
      autoImport: {
        imports: [
          'vue',
          'pinia',
          '@vueuse/core',
          { '@/utils': ['formatDate', 'randomID', 'formatCron'] },
        ],
        dirs: ['./src/stores', './src/composables', './src/features/*/*Store.ts'],
        dts: 'src/auto-imports.d.ts',
        dtsMode: 'overwrite',
      },
      components: { dirs: ['src/components'], dts: 'src/components.d.ts' },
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
  build: { target: ['safari16.4', 'chrome111', 'edge111'] },
  test: {
    environment: 'happy-dom',
    include: ['tests/**/*.test.ts'],
    restoreMocks: true,
  },
})
