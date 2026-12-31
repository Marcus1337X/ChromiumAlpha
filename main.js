import { createApp } from 'vue'
import App from './App.vue'

// Wails v2 couples DisableResize to maximisation. Only disable its frameless
// edge hit zones, and wait for pointer movement before dragging the title bar.
if (window.wails) {
  window.wails.flags.borderThickness = 0
  window.wails.flags.deferDragToMouseMove = true
}

createApp(App).mount('#app')
