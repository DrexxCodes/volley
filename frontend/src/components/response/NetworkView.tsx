import type { Response } from '../../types/models'

export function NetworkView({ res }: { res: Response }) {
  const tls = res.tls
  return (
    <div className="pad stack">
      <dl className="props">
        <dt>Final URL</dt>
        <dd className="mono break">{res.url || '-'}</dd>
        <dt>Protocol</dt>
        <dd>{res.proto || tls?.protocol || '-'}</dd>
        <dt>Remote address</dt>
        <dd className="mono">{res.remoteAddr || '-'}</dd>
        <dt>Connection</dt>
        <dd>{res.connReused ? 'Reused an existing connection' : 'New connection'}</dd>
      </dl>
      <h4 className="subhead">Redirects</h4>
      {res.redirects.length === 0 ? (
        <p className="empty-note">No redirects.</p>
      ) : (
        <ol className="redirects">
          {res.redirects.map((r, i) => (
            <li key={i}>
              <span className="pill pill-info">{r.status}</span> <span className="mono break">{r.from}</span> {'\u2192'}{' '}
              <span className="mono break">{r.to}</span>
            </li>
          ))}
        </ol>
      )}
      <h4 className="subhead">TLS certificate</h4>
      {!tls ? (
        <p className="empty-note">This connection did not use TLS.</p>
      ) : (
        <dl className="props">
          <dt>Version</dt>
          <dd>{tls.version}</dd>
          <dt>Cipher suite</dt>
          <dd className="mono">{tls.cipherSuite}</dd>
          <dt>Server name</dt>
          <dd>{tls.serverName}</dd>
          <dt>Subject</dt>
          <dd className="mono break">{tls.subject}</dd>
          <dt>Issuer</dt>
          <dd className="mono break">{tls.issuer}</dd>
          <dt>Valid from</dt>
          <dd>{tls.notBefore}</dd>
          <dt>Valid until</dt>
          <dd>{tls.notAfter}</dd>
          <dt>DNS names</dt>
          <dd className="mono break">{(tls.dnsNames ?? []).join(', ') || '-'}</dd>
          <dt>Chain length</dt>
          <dd>{tls.chainLength}</dd>
        </dl>
      )}
    </div>
  )
}
