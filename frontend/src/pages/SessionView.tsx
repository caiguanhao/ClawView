import { useParams } from 'react-router-dom'
import { useEffect, useState } from 'react'
import Header from '../components/Header'
import EventCard from '../components/EventCard'

interface SessionData {
  sessionId: string
  filePath: string
  fileSize: number
  totalLines: number
  events: any[]
  hasMore: boolean
  nextOffset: number
}

export default function SessionView() {
  const { sessionId } = useParams()
  const [data, setData] = useState<SessionData | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!sessionId) {
      setData(null)
      return
    }

    const fetchSession = async () => {
      setLoading(true)
      setError(null)
      try {
        const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080'
        const response = await fetch(`${apiUrl}/api/session/${sessionId}`)

        if (!response.ok) {
          const errorData = await response.json()
          throw new Error(errorData.error || 'Failed to fetch session')
        }

        const sessionData = await response.json()
        setData(sessionData)
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Unknown error')
      } finally {
        setLoading(false)
      }
    }

    fetchSession()
  }, [sessionId])

  return (
    <div className="min-h-screen bg-slate-50 dark:bg-slate-900">
      <Header sessionId={sessionId} />

      <main className="container mx-auto px-4 py-6">
        {!sessionId && (
          <div className="text-center py-12">
            <p className="text-slate-600 dark:text-slate-400">
              Enter a session ID to view events
            </p>
          </div>
        )}

        {loading && (
          <div className="text-center py-12">
            <p className="text-slate-600 dark:text-slate-400">Loading...</p>
          </div>
        )}

        {error && (
          <div className="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg p-4">
            <p className="text-red-800 dark:text-red-200">Error: {error}</p>
          </div>
        )}

        {data && !loading && !error && (
          <div className="space-y-4">
            <div className="bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg p-4">
              <h2 className="text-lg font-semibold text-slate-900 dark:text-slate-100 mb-2">
                Session: {data.sessionId}
              </h2>
              <div className="text-sm text-slate-600 dark:text-slate-400 space-y-1">
                <p>File: {data.filePath}</p>
                <p>Total Lines: {data.totalLines}</p>
                <p>Events: {data.events.length}</p>
              </div>
            </div>

            {data.events.length === 0 ? (
              <div className="text-center py-12">
                <p className="text-slate-600 dark:text-slate-400">
                  No events in this session
                </p>
              </div>
            ) : (
              <div className="space-y-4">
                {data.events.map((event, index) => (
                  <EventCard
                    key={index}
                    event={event}
                    lineNumber={index + 1}
                  />
                ))}
              </div>
            )}
          </div>
        )}
      </main>
    </div>
  )
}
