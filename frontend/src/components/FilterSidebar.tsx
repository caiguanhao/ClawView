import { useState } from 'react'

interface FilterSidebarProps {
  onFilterChange: (filters: FilterState) => void
  isMobile?: boolean
  isOpen?: boolean
  onClose?: () => void
}

export interface FilterState {
  eventType: string
  toolName: string
  search: string
  startTime: string
  endTime: string
}

export default function FilterSidebar({
  onFilterChange,
  isMobile = false,
  isOpen = true,
  onClose
}: FilterSidebarProps) {
  const [filters, setFilters] = useState<FilterState>({
    eventType: '',
    toolName: '',
    search: '',
    startTime: '',
    endTime: ''
  })

  const handleFilterChange = (key: keyof FilterState, value: string) => {
    const newFilters = { ...filters, [key]: value }
    setFilters(newFilters)
    onFilterChange(newFilters)
  }

  const handleReset = () => {
    const emptyFilters: FilterState = {
      eventType: '',
      toolName: '',
      search: '',
      startTime: '',
      endTime: ''
    }
    setFilters(emptyFilters)
    onFilterChange(emptyFilters)
  }

  const sidebarClasses = isMobile
    ? `fixed inset-0 z-50 bg-black/50 ${isOpen ? 'block' : 'hidden'}`
    : 'w-80 flex-shrink-0'

  const contentClasses = isMobile
    ? 'fixed bottom-0 left-0 right-0 bg-white dark:bg-slate-800 rounded-t-2xl p-6 max-h-[80vh] overflow-y-auto'
    : 'bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg p-6 sticky top-6'

  return (
    <div className={sidebarClasses} onClick={isMobile ? onClose : undefined}>
      <div className={contentClasses} onClick={(e) => isMobile && e.stopPropagation()}>
        <div className="flex items-center justify-between mb-6">
          <h2 className="text-lg font-semibold text-slate-900 dark:text-slate-100">
            Filters
          </h2>
          {isMobile && (
            <button
              onClick={onClose}
              className="text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200"
            >
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          )}
        </div>

        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">
              Event Type
            </label>
            <select
              value={filters.eventType}
              onChange={(e) => handleFilterChange('eventType', e.target.value)}
              className="w-full px-3 py-2 border border-slate-300 dark:border-slate-600 rounded-lg bg-white dark:bg-slate-700 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            >
              <option value="">All Types</option>
              <option value="message">Message</option>
              <option value="custom">Custom</option>
              <option value="thinking_level_change">Thinking Level Change</option>
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">
              Tool Name
            </label>
            <input
              type="text"
              value={filters.toolName}
              onChange={(e) => handleFilterChange('toolName', e.target.value)}
              placeholder="e.g., read, write"
              className="w-full px-3 py-2 border border-slate-300 dark:border-slate-600 rounded-lg bg-white dark:bg-slate-700 text-slate-900 dark:text-slate-100 placeholder-slate-400 dark:placeholder-slate-500 focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">
              Search
            </label>
            <input
              type="text"
              value={filters.search}
              onChange={(e) => handleFilterChange('search', e.target.value)}
              placeholder="Search in events..."
              className="w-full px-3 py-2 border border-slate-300 dark:border-slate-600 rounded-lg bg-white dark:bg-slate-700 text-slate-900 dark:text-slate-100 placeholder-slate-400 dark:placeholder-slate-500 focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">
              Start Time
            </label>
            <input
              type="datetime-local"
              value={filters.startTime}
              onChange={(e) => handleFilterChange('startTime', e.target.value)}
              className="w-full px-3 py-2 border border-slate-300 dark:border-slate-600 rounded-lg bg-white dark:bg-slate-700 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2">
              End Time
            </label>
            <input
              type="datetime-local"
              value={filters.endTime}
              onChange={(e) => handleFilterChange('endTime', e.target.value)}
              className="w-full px-3 py-2 border border-slate-300 dark:border-slate-600 rounded-lg bg-white dark:bg-slate-700 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
          </div>

          <button
            onClick={handleReset}
            className="w-full px-4 py-2 bg-slate-100 dark:bg-slate-700 text-slate-700 dark:text-slate-300 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-600 transition-colors"
          >
            Reset Filters
          </button>
        </div>
      </div>
    </div>
  )
}
