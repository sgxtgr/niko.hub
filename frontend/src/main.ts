import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './style.css'
import App from './App.vue'
import router from './router'
import { initAnswerSyncListeners } from './api/answerSync'

const app = createApp(App)

app.use(createPinia())
app.use(router)

initAnswerSyncListeners()

app.mount('#app')