import type { ConnectionState } from '../hooks/useSSE'

interface NotificationBarProps {
  connectionState: ConnectionState
  newEventCount: number
  onLoadNew: () => void
  onReconnect: () => void
}

export default function NotificationBar({
  connectionState,
  newEventCount,
  onLoadNew,
  onReconnect,
}: NotificationBarProps) {
  if (connectionState === 'connected') {
    return (
      <div className="fixed bottom-0 left-0 right-0 z-50 bg-emerald-600 dark:bg-emerald-700 text-white px-4 py-2 flex items-center justify-center gap-2 text-sm">
        <span className="relative flex h-2.5 w-2.5">
          <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-white opacity-75"></span>
          <span className="relative inline-flex rounded-full h-2.5 w-2.5 bg-white"></span>
        </span>
        Watching for new events...
      </div>
    )
  }

  if (connectionState === 'new-events') {
    return (
      <button
        onClick={onLoadNew}
        className="fixed bottom-0 left-0 right-0 z-50 bg-amber-500 dark:bg-amber-600 text-white px-4 py-2 flex items-center justify-center gap-2 text-sm hover:bg-amber-600 dark:hover:bg-amber-700 transition-colors cursor-pointer"
      >
        <span className="inline-flex items-center justify-center bg-white text-amber-600 rounded-full h-5 min-w-[1.25rem] px-1 text-xs font-bold">
          {newEventCount}
        </span>
        {newEventCount} new event{newEventCount !== 1 ? 's' : ''} available — Click to load
      </button>
    )
  }

  // disconnected
  return (
    <button
      onClick={onReconnect}
      className="fixed bottom-0 left-0 right-0 z-50 bg-slate-500 dark:bg-slate-600 text-white px-4 py-2 flex items-center justify-center gap-2 text-sm hover:bg-slate-600 dark:hover:bg-slate-700 transition-colors cursor-pointer"
    >
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
      </svg>
      Disconnected — Click to refresh
    </button>
  )
}
