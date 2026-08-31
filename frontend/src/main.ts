import '@wailsio/runtime'
import './assets/main.css'
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ui from '@nuxt/ui/vue-plugin'
import App from './App.vue'

createApp(App).use(createPinia()).use(ui).mount('#app')
