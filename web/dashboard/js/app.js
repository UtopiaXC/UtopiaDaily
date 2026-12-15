import { createApp } from 'vue';
import naive from 'naive-ui';
import 'material-icons/iconfont/material-icons.css';
import '../css/style.css';
import App from './App.vue';

const app = createApp(App);
app.use(naive);
app.mount('#app');
