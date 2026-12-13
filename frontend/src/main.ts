// frontend/src/main.ts
//  Entrypoint for app.

import { createApp } from 'vue'
import { createPinia } from 'pinia';
import '@/css/style.css';
import App from '@/vue/App.vue';

const app = createApp(App);

app.use(createPinia());
app.mount('#app');