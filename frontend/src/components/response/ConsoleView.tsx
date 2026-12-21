export function ConsoleView({ logs }: { logs: string[] }) {
  if (logs.length === 0) return <p className="empty-note pad">Nothing was logged. Use console.log in your scripts.</p>
  return (
    <pre className="code-out pad">
      {logs.map((l, i) => (
        <div key={i} className="log-line">
          {l}
        </div>
      ))}
    </pre>
  )
}
