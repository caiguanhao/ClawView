import { Routes, Route } from 'react-router-dom'
import SessionView from './pages/SessionView'

function App() {
  return (
    <div className="min-h-screen bg-slate-50 dark:bg-slate-900">
      <Routes>
        <Route path="/" element={<SessionView />} />
        <Route path="/session/:sessionId" element={<SessionView />} />
      </Routes>
    </div>
  )
}

export default App
