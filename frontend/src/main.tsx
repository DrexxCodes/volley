import { createRoot } from 'react-dom/client'
import { App } from './App'
import './styles/theme.css'
import './styles/global.css'
import './styles/components.css'
import './styles/request.css'
import './styles/response.css'
import './styles/modals.css'
import './styles/remote.css'

const el = document.getElementById('root')
if (el) createRoot(el).render(<App />)
