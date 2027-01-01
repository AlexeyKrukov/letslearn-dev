import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { Root } from './Root'
import { applyTheme, getAutomaticTheme } from './utils/theme'

applyTheme(getAutomaticTheme(new Date()))

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <Root />
  </StrictMode>,
)
