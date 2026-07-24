import React from 'react'
import {createRoot} from 'react-dom/client'
import '@fontsource/big-shoulders-display/700'
import '@fontsource/big-shoulders-display/800'
import '@fontsource/jetbrains-mono/400'
import '@fontsource/jetbrains-mono/700'
import '@fontsource/ibm-plex-sans/400'
import '@fontsource/ibm-plex-sans/500'

import './styles/tokens.css'
import App from './App'

const container = document.getElementById('root')

const root = createRoot(container!)

root.render(
    <React.StrictMode>
        <App/>
    </React.StrictMode>
)
