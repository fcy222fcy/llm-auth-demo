import {createApp} from 'vue';import App from './App.vue';import {router} from './router';import {restore} from './auth/session';await restore();createApp(App).use(router).mount('#app');
