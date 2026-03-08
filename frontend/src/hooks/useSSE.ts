import { useEffect, useRef, useState, useCallback } from 'react'

export type ConnectionState = 'connected' | 'new-events' | 'disconnected'

interface UseSSEOptions {
  sessionId: string | undefined
  lastOffset: number
  enabled?: boolean
  pollInterval?: number
  reconnectDelay?: number
  maxReconnectDelay?: number
}

interface UseSSEReturn {
  connectionState: ConnectionState
  newEventCount: number
  loadNewEvents: () => void
}

export function useSSE({
  sessionId,
  lastOffset,
  enabled = true,
  pollInterval = 5000,
  reconnectDelay = 1000,
  maxReconnectDelay = 30000,
}: UseSSEOptions): UseSSEReturn {
  const [connectionState, setConnectionState] = useState<ConnectionState>('disconnected')
  const [newEventCount, setNewEventCount] = useState(0)
  const eventSourceRef = useRef<EventSource | null>(null)
  const pollTimerRef = useRef<number | null>(null)
  const reconnectTimerRef = useRef<number | null>(null)
  const reconnectDelayRef = useRef(reconnectDelay)
  const sseFailCountRef = useRef(0)
  const loadCallbackRef = useRef<(() => void) | null>(null)
  const lastOffsetRef = useRef(lastOffset)

  useEffect(() => {
    lastOffsetRef.current = lastOffset
  }, [lastOffset])

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080'
  const sseEnabled = (import.meta.env.VITE_SSE_ENABLED ?? 'true') !== 'false'

  const cleanup = useCallback(() => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
      eventSourceRef.current = null
    }
    if (pollTimerRef.current) {
      clearInterval(pollTimerRef.current)
      pollTimerRef.current = null
    }
    if (reconnectTimerRef.current) {
      clearTimeout(reconnectTimerRef.current)
      reconnectTimerRef.current = null
    }
  }, [])

  const poll = useCallback(async () => {
    if (!sessionId) return
    try {
      const resp = await fetch(
        `${apiUrl}/api/session/${sessionId}/check?lastOffset=${lastOffsetRef.current}`
      )
      if (!resp.ok) return
      const data = await resp.json()
      if (data.hasNewEvents && data.newEventCount > 0) {
        setNewEventCount(data.newEventCount)
        setConnectionState('new-events')
      }
    } catch {
      // polling failure is silent
    }
  }, [sessionId, apiUrl])

  const startPolling = useCallback(() => {
    if (pollTimerRef.current) return
    pollTimerRef.current = window.setInterval(poll, pollInterval)
  }, [poll, pollInterval])

  const connectSSE = useCallback(() => {
    if (!sessionId || !enabled || !sseEnabled) return

    cleanup()

    const url = `${apiUrl}/api/session/${sessionId}/watch?lastOffset=${lastOffsetRef.current}`
    const es = new EventSource(url)
    eventSourceRef.current = es

    es.onopen = () => {
      setConnectionState('connected')
      reconnectDelayRef.current = reconnectDelay
      sseFailCountRef.current = 0
    }

    es.addEventListener('update', (e) => {
      try {
        const data = JSON.parse(e.data)
        if (data.newEventCount > 0) {
          setNewEventCount(data.newEventCount)
          setConnectionState('new-events')
        }
      } catch {
        // ignore parse errors
      }
    })

    es.addEventListener('ping', () => {
      // keep-alive, no action needed
    })

    es.addEventListener('error', () => {
      es.close()
      eventSourceRef.current = null
      setConnectionState('disconnected')

      sseFailCountRef.current++
      if (sseFailCountRef.current >= 3) {
        // Fall back to polling
        startPolling()
        return
      }

      // Reconnect with exponential backoff
      const delay = Math.min(reconnectDelayRef.current, maxReconnectDelay)
      reconnectTimerRef.current = window.setTimeout(() => {
        reconnectDelayRef.current = Math.min(delay * 2, maxReconnectDelay)
        connectSSE()
      }, delay)
    })

    es.onerror = () => {
      // handled by error event listener above
    }
  }, [sessionId, enabled, sseEnabled, apiUrl, cleanup, reconnectDelay, maxReconnectDelay, startPolling])

  const loadNewEvents = useCallback(() => {
    setNewEventCount(0)
    setConnectionState('connected')
    if (loadCallbackRef.current) {
      loadCallbackRef.current()
    }
  }, [])

  useEffect(() => {
    if (!sessionId || !enabled) {
      cleanup()
      setConnectionState('disconnected')
      setNewEventCount(0)
      return
    }

    if (sseEnabled) {
      connectSSE()
    } else {
      setConnectionState('connected')
      startPolling()
    }

    return cleanup
  }, [sessionId, enabled, sseEnabled, lastOffset, connectSSE, startPolling, cleanup])

  return { connectionState, newEventCount, loadNewEvents }
}
