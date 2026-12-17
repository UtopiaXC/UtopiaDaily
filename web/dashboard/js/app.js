import { createApp } from 'vue';
import naive from 'naive-ui';
import 'material-icons/iconfont/material-icons.css';
import '../css/style.css';
import App from './App.vue';

if (typeof document !== 'undefined') {
  const preventPinch = (e) => {
    e.preventDefault();
  };
  document.addEventListener('gesturestart', preventPinch, { passive: false });
  document.addEventListener('gesturechange', preventPinch, { passive: false });
  document.addEventListener('gestureend', preventPinch, { passive: false });
  document.addEventListener('touchmove', (e) => {
    if (e.touches && e.touches.length > 1) e.preventDefault();
  }, { passive: false });
}

const app = createApp(App);
app.use(naive);
app.mount('#app');
