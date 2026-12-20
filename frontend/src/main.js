import {createApp} from 'vue'
import App from './App.vue'
import TrayPanel from './TrayPanel.vue'
import './style.css'

const tray = new URLSearchParams(window.location.search).get('view') === 'tray'
createApp(tray ? TrayPanel : App).mount('#app')
