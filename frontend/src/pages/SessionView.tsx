import { useParams } from 'react-router-dom'
import { useEffect, useState } from 'react'
import Header from '../components/Header'
import EventCard from '../components/EventCard'
import LoadingSkeleton from '../components/LoadingSkeleton'
import FilterSidebar, { FilterState } from '../components/FilterSidebar'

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
  const [filters, setFilters] = useState<FilterState>({
    eventType: '',
    toolName: '',
    search: '',
    startTime: '',
    endTime: ''
  })
  const [isMobileFilterOpen, setIsMobileFilterOpen] = useState(false)
  const [isMobile, setIsMobile] = useState(false)

  useEffect(() => {
    const checkMobile = () => {
      setIsMobile(window.innerWidth < 768)
    }
    checkMobile()
    window.addEventListener('resize', checkMobile)
    return () => window.removeEventListener('resize', checkMobile)
  }, [])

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
        const params = new URLSearchParams()
        if (filters.eventType) params.append('eventType', filters.eventType)
        if (filters.toolName) params.append('toolName', filters.toolName)
        if (filters.search) params.append('search', filters.search)
        if (filters.startTime) params.append('startTime', new Date(filters.startTime).toISOString())
        if (filters.endTime) params.append('endTime', new Date(filters.endTime).toISOString())

        const url = `${apiUrl}/api/session/${sessionId}${params.toString() ? '?' + params.toString() : ''}`
        const response = await fetch(url)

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
  }, [sessionId, filters])

  return (
    <div className="min-h-screen bg-slate-50 dark:bg-slate-900">
      <Header sessionId={sessionId} />

      <div className="container mx-auto px-4 py-6">
        {!sessionId && (
          <div className="text-center py-12">
            <p className="text-slate-600 dark:text-slate-400">
              Enter a session ID to view events
            </p>
          </div>
        )}

        {sessionId && (
          <div className="flex flex-col lg:flex-row gap-6">
            {/* Desktop sidebar */}
            {!isMobile && (
              <FilterSidebar
                onFilterChange={setFilters}
                isMobile={false}
              />
            )}

            {/* Main content */}
            <div className="flex-1 min-w-0">
              {/* Mobile filter button */}
              {isMobile && (
                <button
                  onClick={() => setIsMobileFilterOpen(true)}
                  className="mb-4 w-full px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors flex items-center justify-center gap-2"
                >
                  <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z" />
                  </svg>
                  Filters
                </button>
              )}

              {loading && <LoadingSkeleton />}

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
            </div>

            {/* Mobile filter bottom sheet */}
            {isMobile && (
              <FilterSidebar
                onFilterChange={setFilters}
                isMobile={true}
                isOpen={isMobileFilterOpen}
                onClose={() => setIsMobileFilterOpen(false)}
              />
            )}
          </div>
        )}
      </div>
    </div>
  )
}
