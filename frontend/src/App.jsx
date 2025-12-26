import { useState, useEffect } from 'react'
import './App.css'

const API_URL = 'http://localhost:8080/api'

function App() {
  const [url, setUrl] = useState('')
  const [result, setResult] = useState(null)
  const [urls, setUrls] = useState([])
  const [loading, setLoading] = useState(false)
  const [loadingUrls, setLoadingUrls] = useState(true)
  const [toast, setToast] = useState(null)

  useEffect(() => {
    fetchUrls()
  }, [])

  const showToast = (message, type = 'success') => {
    setToast({ message, type })
    setTimeout(() => setToast(null), 2500)
  }

  const fetchUrls = async () => {
    try {
      const res = await fetch(`${API_URL}/urls`)
      if (res.ok) {
        const data = await res.json()
        setUrls(data || [])
      }
    } catch (err) {
      console.error('Error:', err)
    } finally {
      setLoadingUrls(false)
    }
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (!url.trim()) return

    setLoading(true)
    try {
      const res = await fetch(`${API_URL}/shorten`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ url: url.trim() }),
      })

      if (res.ok) {
        const data = await res.json()
        setResult(data)
        setUrl('')
        fetchUrls()
        showToast('URL shortened!')
      } else {
        showToast('Failed to shorten URL', 'error')
      }
    } catch (err) {
      showToast('Cannot connect to server', 'error')
    } finally {
      setLoading(false)
    }
  }

  const copyUrl = (text) => {
    navigator.clipboard.writeText(text)
    showToast('Copied!')
  }

  const deleteUrl = async (code) => {
    try {
      const res = await fetch(`${API_URL}/urls/${code}`, { method: 'DELETE' })
      if (res.ok) {
        fetchUrls()
        showToast('Deleted!')
        if (result?.short_code === code) setResult(null)
      }
    } catch (err) {
      showToast('Failed to delete', 'error')
    }
  }

  const formatDate = (date) => {
    return new Date(date).toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
    })
  }

  return (
    <div>
      <header className="header">
        <div className="container">
          <a href="/" className="logo">URL<span>Shortener</span></a>
        </div>
      </header>

      <main className="main">
        <div className="container">
          <h1 className="title">Shorten your URLs</h1>
          <p className="subtitle">Paste a long URL and get a short link instantly.</p>

          <form className="form" onSubmit={handleSubmit}>
            <input
              type="text"
              className="input"
              placeholder="Enter your URL here..."
              value={url}
              onChange={(e) => setUrl(e.target.value)}
            />
            <button type="submit" className="btn btn-primary" disabled={loading}>
              {loading ? 'Wait...' : 'Shorten'}
            </button>
          </form>

          {result && (
            <div className="result">
              <div className="result-label">Your short URL:</div>
              <div className="result-url">
                <a href={result.short_url} target="_blank" rel="noopener noreferrer">
                  {result.short_url}
                </a>
                <button className="btn btn-secondary" onClick={() => copyUrl(result.short_url)}>
                  Copy
                </button>
              </div>
              <div className="result-original">Original: {result.original_url}</div>
            </div>
          )}

          <div className="section-title">
            <span>Your Links</span>
            <button className="btn btn-secondary" onClick={fetchUrls}>Refresh</button>
          </div>

          {loadingUrls ? (
            <div className="loading">Loading...</div>
          ) : urls.length === 0 ? (
            <div className="empty">No links yet. Create one above!</div>
          ) : (
            <div className="url-list">
              {urls.map((item) => (
                <div key={item.id} className="url-item">
                  <div className="url-item-header">
                    <a href={item.short_url} target="_blank" rel="noopener noreferrer" className="url-item-short">
                      {item.short_url}
                    </a>
                    <div className="url-item-actions">
                      <button className="btn btn-secondary" onClick={() => copyUrl(item.short_url)}>Copy</button>
                      <button className="btn btn-danger" onClick={() => deleteUrl(item.short_code)}>Delete</button>
                    </div>
                  </div>
                  <div className="url-item-original">{item.original_url}</div>
                  <div className="url-item-stats">
                    <span><strong>{item.clicks}</strong> clicks</span>
                    <span>Created {formatDate(item.created_at)}</span>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </main>

      {toast && <div className={`toast toast-${toast.type}`}>{toast.message}</div>}
    </div>
  )
}

export default App
