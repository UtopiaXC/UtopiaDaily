import { createApp } from 'vue'
import './style.css'
import App from './App.vue'

if (typeof document !== 'undefined') {
  const preventPinch = (e) => {
    e.preventDefault()
  }
  document.addEventListener('gesturestart', preventPinch, { passive: false })
  document.addEventListener('gesturechange', preventPinch, { passive: false })
  document.addEventListener('gestureend', preventPinch, { passive: false })
  document.addEventListener('touchmove', (e) => {
    if (e.touches && e.touches.length > 1) e.preventDefault()
  }, { passive: false })
}

createApp(App).mount('#app')
