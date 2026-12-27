import '@fontsource/lxgw-wenkai/index.css'
import '@fontsource/lxgw-wenkai/700.css'
import 'heti/umd/heti.min.css'
import './styles/theme.css'

import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import { getInitialLocale, i18n, syncDocumentLocale } from './i18n'
import { router } from './router'

syncDocumentLocale(getInitialLocale())

const app = createApp(App)
app.use(createPinia())
app.use(i18n)
app.use(router)
app.mount('#app')
