import type { Cookie } from '../../types/models'

export function CookiesView({ cookies }: { cookies: Cookie[] }) {
  if (cookies.length === 0) return <p className="empty-note pad">This response did not set any cookies.</p>
  return (
    <div className="pad">
      <table className="data-table">
        <thead>
          <tr>
            <th>Name</th>
            <th>Value</th>
            <th>Domain</th>
            <th>Path</th>
            <th>Expires</th>
            <th>Flags</th>
          </tr>
        </thead>
        <tbody>
          {cookies.map((c, i) => {
            const flags = [c.secure ? 'Secure' : '', c.httpOnly ? 'HttpOnly' : '', c.sameSite ? 'SameSite=' + c.sameSite : '']
              .filter(Boolean)
              .join(', ')
            return (
              <tr key={i}>
                <td className="mono">{c.name}</td>
                <td className="mono break">{c.value}</td>
                <td>{c.domain}</td>
                <td className="mono">{c.path}</td>
                <td>{c.expires ?? (c.maxAge ? 'in ' + c.maxAge + 's' : 'Session')}</td>
                <td>{flags}</td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
