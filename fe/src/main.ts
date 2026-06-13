import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { router } from './app/router'
import App from './App.vue'
import './styles/global.css'

createApp(App)
  .use(createPinia())
  .use(router)
  .mount('#app')