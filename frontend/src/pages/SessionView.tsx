import { useParams } from 'react-router-dom'
import { useEffect, useState } from 'react'
import Header from '../components/Header'
import EventCard from '../components/EventCard'
import LoadingSkeleton from '../components/LoadingSkeleton'
import FilterSidebar, { FilterState } from '../components/FilterSidebar'
import { useToast } from '../components/ToastContainer'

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
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [isNetworkError, setIsNetworkError] = useState(false)
  const [filters, setFilters] = useState<FilterState>({
    eventType: '',
    toolName: '',
    search: '',
    startTime: '',
    endTime: ''
  })
  const [isMobileFilterOpen, setIsMobileFilterOpen] = useState(false)
  const [isMobile, setIsMobile] = useState(false)
  const { showToast } = useToast()

  useEffect(() => {
    const checkMobile = () => {
      setIsMobile(window.innerWidth < 768)
    }
    checkMobile()
    window.addEventListener('resize', checkMobile)
    return () => window.removeEventListener('resize', checkMobile)
  }, [])

  const fetchSession = async (offset = 0, append = false) => {
    if (append) {
      setLoadingMore(true)
    } else {
      setLoading(true)
    }
    setError(null)
    setIsNetworkError(false)
    try {
      const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080'
      const params = new URLSearchParams()
      if (filters.eventType) params.append('eventType', filters.eventType)
      if (filters.toolName) params.append('toolName', filters.toolName)
      if (filters.search) params.append('search', filters.search)
      if (filters.startTime) params.append('startTime', new Date(filters.startTime).toISOString())
      if (filters.endTime) params.append('endTime', new Date(filters.endTime).toISOString())
      if (offset > 0) params.append('offset', offset.toString())

      const url = `${apiUrl}/api/session/${sessionId}${params.toString() ? '?' + params.toString() : ''}`
      const response = await fetch(url)

      if (!response.ok) {
        const errorData = await response.json()
        const errorMsg = errorData.error || 'Failed to fetch session'
        setError(errorMsg)
        showToast(errorMsg, 'error')
        throw new Error(errorMsg)
      }

      const sessionData = await response.json()
      if (append && data) {
        setData({
          ...sessionData,
          events: [...data.events, ...sessionData.events]
        })
      } else {
        setData(sessionData)
      }
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : 'Unknown error'
      if (err instanceof TypeError && err.message.includes('fetch')) {
        setIsNetworkError(true)
        setError('Network error. Please check your connection.')
        showToast('Network error. Please check your connection.', 'error')
      } else {
        setError(errorMsg)
      }
    } finally {
      setLoading(false)
      setLoadingMore(false)
    }
  }

  const loadMore = () => {
    if (data && data.hasMore && !loadingMore) {
      fetchSession(data.nextOffset, true)
    }
  }

  const handleExport = async () => {
    if (!sessionId) return

    try {
      const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080'
      const params = new URLSearchParams()
      if (filters.eventType) params.append('eventType', filters.eventType)
      if (filters.toolName) params.append('toolName', filters.toolName)
      if (filters.search) params.append('search', filters.search)
      if (filters.startTime) params.append('startTime', new Date(filters.startTime).toISOString())
      if (filters.endTime) params.append('endTime', new Date(filters.endTime).toISOString())

      const url = `${apiUrl}/api/session/${sessionId}/export${params.toString() ? '?' + params.toString() : ''}`
      const response = await fetch(url)

      if (!response.ok) {
        throw new Error('Failed to export PDF')
      }

      const blob = await response.blob()
      const downloadUrl = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = downloadUrl
      const timestamp = new Date().toISOString().replace(/[:.]/g, '-').slice(0, -5)
      link.download = `session-${sessionId}-${timestamp}.pdf`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(downloadUrl)

      showToast('PDF exported successfully', 'success')
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : 'Failed to export PDF'
      showToast(errorMsg, 'error')
    }
  }

  useEffect(() => {
    const handleScroll = () => {
      if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 500) {
        loadMore()
      }
    }

    window.addEventListener('scroll', handleScroll)
    return () => window.removeEventListener('scroll', handleScroll)
  }, [data, loadingMore])

  useEffect(() => {
    if (!sessionId) {
      setData(null)
      return
    }

    fetchSession()
    // eslint-disable-next-line react-hooks/exhaustive-deps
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
                  <p className="text-red-800 dark:text-red-200 mb-3">Error: {error}</p>
                  {isNetworkError && (
                    <button
                      onClick={() => fetchSession()}
                      className="px-4 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700 transition-colors flex items-center gap-2"
                    >
                      <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                      </svg>
                      Retry
                    </button>
                  )}
                </div>
              )}

              {data && !loading && !error && (
                <div className="space-y-4">
                  <div className="bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg p-4">
                    <div className="flex items-start justify-between">
                      <div className="flex-1">
                        <h2 className="text-lg font-semibold text-slate-900 dark:text-slate-100 mb-2">
                          Session: {data.sessionId}
                        </h2>
                        <div className="text-sm text-slate-600 dark:text-slate-400 space-y-1">
                          <p>File: {data.filePath}</p>
                          <p>Total Lines: {data.totalLines}</p>
                          <p>Events: {data.events.length}</p>
                        </div>
                      </div>
                      <button
                        onClick={handleExport}
                        className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors flex items-center gap-2"
                      >
                        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                        </svg>
                        Export PDF
                      </button>
                    </div>
                  </div>

                  {data.events.length === 0 ? (
                    <div className="text-center py-12">
                      <p className="text-slate-600 dark:text-slate-400">
                        No events in this session
                      </p>
                    </div>
                  ) : (
                    <>
                      <div className="space-y-4">
                        {data.events.map((event, index) => (
                          <EventCard
                            key={index}
                            event={event}
                            lineNumber={index + 1}
                          />
                        ))}
                      </div>

                      {loadingMore && (
                        <div className="text-center py-4">
                          <div className="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
                          <p className="text-sm text-slate-600 dark:text-slate-400 mt-2">Loading more events...</p>
                        </div>
                      )}
                    </>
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
