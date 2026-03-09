import { useState, useMemo } from 'react'
import { Copy, Check, ChevronDown, ChevronUp, FileText } from 'lucide-react'
import { useToast } from './ToastContainer'
import { extractContent } from '../utils/contentExtractor'
import DetailsModal from './DetailsModal'
import Markdown from './Markdown'

interface EventCardProps {
  event: any
  lineNumber: number
}

const MAX_CONTENT_SIZE = 100 * 1024 // 100KB threshold for truncation

export default function EventCard({ event, lineNumber }: EventCardProps) {
  const [copied, setCopied] = useState(false)
  const [expanded, setExpanded] = useState(false)
  const [showDetails, setShowDetails] = useState(false)
  const { showToast } = useToast()

  const { isTruncated, fullSize } = useMemo(() => {
    const jsonString = JSON.stringify(event)
    const size = new Blob([jsonString]).size
    if (size > MAX_CONTENT_SIZE) {
      return { isTruncated: true, fullSize: (size / 1024).toFixed(1) + ' KB' }
    }
    return { isTruncated: false, fullSize: null }
  }, [event])

  const content = useMemo(() => extractContent(event), [event])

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
      session: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
      error: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
    }
    return colors[type] || 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-200'
  }

  const getRoleBadge = () => {
    const rawEvent = event.raw || event
    const role = rawEvent.message?.role
    if (!role) return null
    const colors: Record<string, string> = {
      user: 'bg-cyan-100 text-cyan-800 dark:bg-cyan-900 dark:text-cyan-200',
      assistant: 'bg-indigo-100 text-indigo-800 dark:bg-indigo-900 dark:text-indigo-200',
      toolResult: 'bg-teal-100 text-teal-800 dark:bg-teal-900 dark:text-teal-200',
    }
    return (
      <span className={`px-2 py-1 rounded text-xs font-medium ${colors[role] || 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-200'}`}>
        {content.label}
      </span>
    )
  }

  return (
    <>
      <div className="bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg p-4 shadow-sm">
        <div className="flex items-start justify-between mb-2">
          <div className="flex items-center gap-2 flex-wrap">
            <span className={`px-2 py-1 rounded text-xs font-medium ${getEventTypeBadge(event.type)}`}>
              {event.type}
            </span>
            {getRoleBadge()}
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

          <div className="flex items-center gap-1">
            <button
              onClick={() => setShowDetails(true)}
              className="p-2 hover:bg-slate-100 dark:hover:bg-slate-700 rounded transition-colors"
              title="View details"
            >
              <FileText className="w-4 h-4 text-slate-600 dark:text-slate-400" />
            </button>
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
        </div>

        {/* Extracted content preview */}
        {content.text && (
          <div className="mt-1 mb-2">
            {event.type === 'message' ? (
              <div className="text-sm text-slate-700 dark:text-slate-300 prose prose-sm dark:prose-invert max-w-none">
                <Markdown
                  content={isTruncated && !expanded
                    ? content.text.substring(0, 500) + (content.text.length > 500 ? '...' : '')
                    : content.text}
                />
              </div>
            ) : (
              <pre className="text-sm text-slate-700 dark:text-slate-300 whitespace-pre-wrap break-words font-mono bg-slate-50 dark:bg-slate-900 rounded p-2 max-h-40 overflow-hidden">
                {isTruncated && !expanded
                  ? content.text.substring(0, 500) + (content.text.length > 500 ? '...' : '')
                  : content.text}
              </pre>
            )}
          </div>
        )}

        {/* Thinking content */}
        {content.thinking && (
          <div className="mt-2 mb-2">
            <div className="flex items-center gap-2 mb-1">
              <span className="text-xs font-semibold text-purple-600 dark:text-purple-400">
                💭 Thinking
              </span>
            </div>
            <div className="text-sm text-slate-700 dark:text-slate-300 bg-purple-50 dark:bg-purple-900/20 border border-purple-200 dark:border-purple-800 rounded p-3 whitespace-pre-wrap break-words">
              {isTruncated && !expanded
                ? content.thinking.substring(0, 500) + (content.thinking.length > 500 ? '...' : '')
                : content.thinking}
            </div>
          </div>
        )}

        {/* Tool calls table */}
        {content.toolCalls && content.toolCalls.length > 0 && (
          <div className="mt-2 overflow-x-auto">
            <table className="min-w-full border border-slate-300 dark:border-slate-600 rounded text-sm">
              <thead>
                <tr className="bg-slate-100 dark:bg-slate-700">
                  <th className="px-3 py-2 text-left font-semibold text-slate-700 dark:text-slate-300 border-b border-r border-slate-300 dark:border-slate-600">
                    Tool
                  </th>
                  <th className="px-3 py-2 text-left font-semibold text-slate-700 dark:text-slate-300 border-b border-r border-slate-300 dark:border-slate-600">
                    Argument
                  </th>
                  <th className="px-3 py-2 text-left font-semibold text-slate-700 dark:text-slate-300 border-b border-slate-300 dark:border-slate-600">
                    Value
                  </th>
                </tr>
              </thead>
              <tbody>
                {content.toolCalls.map((tc, i) => {
                  const args = Object.entries(tc.arguments)
                  if (args.length === 0) {
                    return (
                      <tr key={i} className="border-b border-slate-200 dark:border-slate-700 last:border-b-0">
                        <td className="px-3 py-2 font-medium text-slate-700 dark:text-slate-300 border-r border-slate-300 dark:border-slate-600">
                          <span className="px-2 py-0.5 rounded text-xs font-medium bg-orange-100 text-orange-800 dark:bg-orange-900 dark:text-orange-200">
                            {tc.name}
                          </span>
                        </td>
                        <td className="px-3 py-2 text-slate-600 dark:text-slate-400 border-r border-slate-300 dark:border-slate-600" colSpan={2}>
                          No arguments
                        </td>
                      </tr>
                    )
                  }
                  return args.map(([key, value], argIndex) => (
                    <tr key={`${i}-${argIndex}`} className="border-b border-slate-200 dark:border-slate-700 last:border-b-0">
                      {argIndex === 0 && (
                        <td
                          className="px-3 py-2 font-medium text-slate-700 dark:text-slate-300 border-r border-slate-300 dark:border-slate-600 align-top"
                          rowSpan={args.length}
                        >
                          <span className="px-2 py-0.5 rounded text-xs font-medium bg-orange-100 text-orange-800 dark:bg-orange-900 dark:text-orange-200">
                            {tc.name}
                          </span>
                        </td>
                      )}
                      <td className="px-3 py-2 font-mono text-xs text-slate-700 dark:text-slate-300 border-r border-slate-300 dark:border-slate-600 align-top">
                        {key}
                      </td>
                      <td className="px-3 py-2 font-mono text-xs text-slate-600 dark:text-slate-400 break-all align-top">
                        {typeof value === 'string' ? value : JSON.stringify(value, null, 2)}
                      </td>
                    </tr>
                  ))
                })}
              </tbody>
            </table>
          </div>
        )}

        {isTruncated && (
          <div className="mt-2 pt-2 border-t border-slate-200 dark:border-slate-700">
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

      {showDetails && (
        <DetailsModal event={event} onClose={() => setShowDetails(false)} />
      )}
    </>
  )
}
