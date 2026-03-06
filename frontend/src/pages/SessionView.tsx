import { useParams } from 'react-router-dom'

export default function SessionView() {
  const { sessionId } = useParams()

  return (
    <div className="container mx-auto p-4">
      <h1 className="text-2xl font-bold mb-4">ClawView</h1>
      {sessionId ? (
        <p>Viewing session: {sessionId}</p>
      ) : (
        <p>Enter a session ID to view</p>
      )}
    </div>
  )
}
