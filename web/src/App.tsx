import { useEffect, useState } from 'react'
import './App.css'

type Status = 'checking' | 'up' | 'down'

function App() {
  const [status, setStatus] = useState<Status>('checking')

  useEffect(() => {
    fetch('/health')
      .then((res) => setStatus(res.ok ? 'up' : 'down'))
      .catch(() => setStatus('down'))
  }, [])

  return (
    <main>
      <h1>BFG</h1>
      <p>Game tracker</p>
      <p data-testid="tracker-status">tracker-service: {status}</p>
    </main>
  )
}

export default App
