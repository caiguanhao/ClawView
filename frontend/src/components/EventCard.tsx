import { useState, useMemo } from 'react'
import { Copy, Check, ChevronDown, ChevronUp } from 'lucide-react'
import JsonView from 'react18-json-view'
import 'react18-json-view/src/style.css'
import { useToast } from './ToastContainer'

interface EventCardProps {
  event: any
  lineNumber: number
}

const MAX_CONTENT_SIZE = 100 * 1024 // 100KB threshold for truncation

export default function EventCard({ event, lineNumber }: EventCardProps) {
  const [copied, setCopied] = useState(false)
  const [expanded, setExpanded] = useState(false)
  const { showToast } = useToast()

  // Check if content is too large and needs truncation
  const { isTruncated, displayEvent, fullSize } = useMemo(() => {
    const jsonString = JSON.stringify(event)
    const size = new Blob([jsonString]).size

    if (size > MAX_CONTENT_SIZE && !expanded) {
      // Truncate the event data
      const truncated = JSON.parse(JSON.stringify(event))
      const truncateContent = (obj: any, depth = 0): any => {
        if (depth > 3) return obj // Don't go too deep

        if (typeof obj === 'string' && obj.length > 1000) {
          return obj.substring(0, 1000) + '... [truncated]'
        }

        if (Array.isArray(obj)) {
          return obj.slice(0, 10).map(item => truncateContent(item, depth + 1))
        }

        if (obj && typeof obj === 'object') {
          const result: any = {}
          let count = 0
          for (const [key, value] of Object.entries(obj)) {
            if (count++ > 20) break // Limit number of keys
            result[key] = truncateContent(value, depth + 1)
          }
          return result
        }

        return obj
      }

      return {
        isTruncated: true,
        displayEvent: truncateContent(truncated),
        fullSize: (size / 1024).toFixed(1) + ' KB'
      }
    }

    return {
      isTruncated: false,
      displayEvent: event,
      fullSize: null
    }
  }, [event, expanded])

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(JSON.stringify(event, null, 2))
      setCopied(true)
      showToast('Copied to clipboard', 'success')
      setTimeout(() => setCopied(false), 2000)
    } catch (err) {
      console.error('Failed to copy:', err)
      showToast('Failed to copy', 'error')
    }
  }

  const getEventTypeBadge = (type: string) => {
    const colors: Record<string, string> = {
      message: 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200',
      custom: 'bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-200',
      thinking_level_change: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200',
      session_header: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    }
    return colors[type] || 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-200'
  }

  return (
    <div className="bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg p-4 shadow-sm">
      <div className="flex items-start justify-between mb-3">
        <div className="flex items-center gap-2 flex-wrap">
          <span className={`px-2 py-1 rounded text-xs font-medium ${getEventTypeBadge(event.type)}`}>
            {event.type}
          </span>
          <span className="text-xs text-slate-500 dark:text-slate-400">
            Line {lineNumber}
          </span>
          {event.timestamp && (
            <span className="text-xs text-slate-500 dark:text-slate-400">
              {new Date(event.timestamp).toLocaleString()}
            </span>
          )}
          {isTruncated && (
            <span className="text-xs text-amber-600 dark:text-amber-400 font-medium">
              Large content ({fullSize})
            </span>
          )}
        </div>

        <button
          onClick={handleCopy}
          className="p-2 hover:bg-slate-100 dark:hover:bg-slate-700 rounded transition-colors"
          title="Copy to clipboard"
        >
          {copied ? (
            <Check className="w-4 h-4 text-green-600" />
          ) : (
            <Copy className="w-4 h-4 text-slate-600 dark:text-slate-400" />
          )}
        </button>
      </div>

      <div className="text-sm">
        <JsonView
          src={displayEvent}
          collapsed={1}
          theme="default"
          dark={false}
        />
      </div>

      {isTruncated && (
        <div className="mt-3 pt-3 border-t border-slate-200 dark:border-slate-700">
          <button
            onClick={() => setExpanded(!expanded)}
            className="flex items-center gap-2 text-sm text-blue-600 dark:text-blue-400 hover:text-blue-700 dark:hover:text-blue-300 transition-colors"
          >
            {expanded ? (
              <>
                <ChevronUp className="w-4 h-4" />
                Show less
              </>
            ) : (
              <>
                <ChevronDown className="w-4 h-4" />
                View full content
              </>
            )}
          </button>
        </div>
      )}
    </div>
  )
}
