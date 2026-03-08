import { useState, useEffect } from 'react'
import { X, Copy, Check } from 'lucide-react'
import { useToast } from './ToastContainer'

interface DetailsModalProps {
  event: any
  onClose: () => void
}

export default function DetailsModal({ event, onClose }: DetailsModalProps) {
  const [copied, setCopied] = useState(false)
  const { showToast } = useToast()

  const jsonString = JSON.stringify(event, null, 2)

  const handleCopyAll = async () => {
    try {
      await navigator.clipboard.writeText(jsonString)
      setCopied(true)
      showToast('Copied to clipboard', 'success')
      setTimeout(() => setCopied(false), 2000)
    } catch {
      showToast('Failed to copy', 'error')
    }
  }

  const handleBackdropClick = (e: React.MouseEvent) => {
    if (e.target === e.currentTarget) onClose()
  }

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [onClose])

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      onClick={handleBackdropClick}
    >
      <div className="bg-white dark:bg-slate-800 rounded-lg shadow-xl w-[90vw] max-w-4xl max-h-[85vh] flex flex-col">
        <div className="flex items-center justify-between px-4 py-3 border-b border-slate-200 dark:border-slate-700">
          <h2 className="text-sm font-semibold text-slate-800 dark:text-slate-200">
            Event Details
            {event.type && (
              <span className="ml-2 text-xs font-normal text-slate-500 dark:text-slate-400">
                ({event.type})
              </span>
            )}
          </h2>
          <div className="flex items-center gap-2">
            <button
              onClick={handleCopyAll}
              className="p-1.5 hover:bg-slate-100 dark:hover:bg-slate-700 rounded transition-colors"
              title="Copy entire JSON"
            >
              {copied ? (
                <Check className="w-4 h-4 text-green-600" />
              ) : (
                <Copy className="w-4 h-4 text-slate-600 dark:text-slate-400" />
              )}
            </button>
            <button
              onClick={onClose}
              className="p-1.5 hover:bg-slate-100 dark:hover:bg-slate-700 rounded transition-colors"
              title="Close"
            >
              <X className="w-4 h-4 text-slate-600 dark:text-slate-400" />
            </button>
          </div>
        </div>
        <div className="flex-1 overflow-auto p-4">
          <pre className="text-sm font-mono whitespace-pre-wrap break-words">
            <SyntaxHighlightedJson json={jsonString} />
          </pre>
        </div>
      </div>
    </div>
  )
}

function SyntaxHighlightedJson({ json }: { json: string }) {
  // Tokenize JSON for syntax highlighting
  const tokens = tokenizeJson(json)
  return (
    <>
      {tokens.map((token, i) => (
        <span key={i} className={tokenClass(token.type)}>
          {token.value}
        </span>
      ))}
    </>
  )
}

type TokenType = 'key' | 'string' | 'number' | 'boolean' | 'null' | 'punctuation' | 'whitespace'

interface Token {
  type: TokenType
  value: string
}

function tokenizeJson(json: string): Token[] {
  const tokens: Token[] = []
  let i = 0
  let expectKey = false

  while (i < json.length) {
    const ch = json[i]

    // Whitespace
    if (/\s/.test(ch)) {
      let ws = ''
      while (i < json.length && /\s/.test(json[i])) ws += json[i++]
      tokens.push({ type: 'whitespace', value: ws })
      continue
    }

    // Punctuation that signals next string might be a key
    if (ch === '{' || ch === ',') {
      tokens.push({ type: 'punctuation', value: ch })
      expectKey = true
      i++
      continue
    }

    if (ch === '}' || ch === '[' || ch === ']' || ch === ':') {
      tokens.push({ type: 'punctuation', value: ch })
      if (ch === ':') expectKey = false
      i++
      continue
    }

    // String
    if (ch === '"') {
      let str = '"'
      i++
      while (i < json.length) {
        if (json[i] === '\\') {
          str += json[i] + (json[i + 1] || '')
          i += 2
        } else if (json[i] === '"') {
          str += '"'
          i++
          break
        } else {
          str += json[i]
          i++
        }
      }
      tokens.push({ type: expectKey ? 'key' : 'string', value: str })
      continue
    }

    // Number
    if (/[-\d]/.test(ch)) {
      let num = ''
      while (i < json.length && /[-\d.eE+]/.test(json[i])) num += json[i++]
      tokens.push({ type: 'number', value: num })
      continue
    }

    // Boolean / null
    if (json.startsWith('true', i)) {
      tokens.push({ type: 'boolean', value: 'true' })
      i += 4
      continue
    }
    if (json.startsWith('false', i)) {
      tokens.push({ type: 'boolean', value: 'false' })
      i += 5
      continue
    }
    if (json.startsWith('null', i)) {
      tokens.push({ type: 'null', value: 'null' })
      i += 4
      continue
    }

    // Fallback
    tokens.push({ type: 'punctuation', value: ch })
    i++
  }

  return tokens
}

function tokenClass(type: TokenType): string {
  switch (type) {
    case 'key':
      return 'text-blue-700 dark:text-blue-400'
    case 'string':
      return 'text-green-700 dark:text-green-400'
    case 'number':
      return 'text-orange-600 dark:text-orange-400'
    case 'boolean':
      return 'text-purple-600 dark:text-purple-400'
    case 'null':
      return 'text-red-500 dark:text-red-400'
    default:
      return 'text-slate-700 dark:text-slate-300'
  }
}
