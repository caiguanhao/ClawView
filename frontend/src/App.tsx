import { Routes, Route } from 'react-router-dom'
import SessionView from './pages/SessionView'
import { ToastProvider } from './components/ToastContainer'

function App() {
  return (
    <ToastProvider>
      <div className="min-h-screen bg-slate-50 dark:bg-slate-900">
        <Routes>
          <Route path="/session/" element={<SessionView />} />
          <Route path="/session/:sessionId" element={<SessionView />} />
        </Routes>
      </div>
    </ToastProvider>
  )
}

export default App
