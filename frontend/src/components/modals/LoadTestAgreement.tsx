import { useState } from 'react'
import { Modal } from './Modal'

// Bump the version when the wording changes, so everyone agrees again.
const KEY = 'volley.loadtest.terms.v1'

export function hasAcceptedLoadTestTerms(): boolean {
  try {
    return localStorage.getItem(KEY) !== null
  } catch {
    return false
  }
}

const TERMS: [string, string][] = [
  [
    'Purpose',
    'Load testing is provided EXPRESSLY for developers to test the performance and reliability of their own APIs.',
  ],
  [
    'Authorisation',
    'You may only test systems that you own, or for which you have the owner’s prior written permission. Where a hosting or third-party provider restricts load testing, you must obtain its approval too.',
  ],
  [
    'Prohibited use',
    'Any illegal or unauthorised use is strictly prohibited. This includes denial-of-service attacks, disrupting or degrading any service, and bypassing rate limits or security controls.',
  ],
  [
    'Your responsibility',
    'You are solely responsible for every test you run and its consequences. Unauthorised testing may be an offence under applicable law, including Nigeria’s Cybercrimes (Prohibition, Prevention, etc.) Act 2015, as amended.',
  ],
  [
    'No liability',
    'To the fullest extent permitted by law, Drexx Technologies and Volley’s contributors accept no liability for any damage, loss or legal claim arising from your use of this feature.',
  ],
]

export function LoadTestAgreement({ onAccept, onClose }: { onAccept: () => void; onClose: () => void }) {
  const [checked, setChecked] = useState(false)

  const accept = () => {
    try {
      localStorage.setItem(KEY, new Date().toISOString())
    } catch {
      // Without storage the agreement is simply asked again next time.
    }
    onAccept()
  }

  return (
    <Modal
      title="Load testing: terms of use"
      onClose={onClose}
      width={620}
      footer={
        <>
          <button type="button" className="btn" onClick={onClose}>Decline</button>
          <button type="button" className="btn btn-primary" disabled={!checked} onClick={accept}>Agree and continue</button>
        </>
      }
    >
      <div className="stack">
        <div className="callout callout-warn">Read and accept these terms before running a load test.</div>
        <ol>
          {TERMS.map(([heading, body]) => (
            <li key={heading} style={{ marginBottom: 8 }}>
              <strong>{heading}.</strong> {body}
            </li>
          ))}
        </ol>
        <label className="check">
          <input type="checkbox" checked={checked} onChange={(e) => setChecked(e.target.checked)} />
          I have read and agree to these terms, and I am authorised to test the target system.
        </label>
      </div>
    </Modal>
  )
}
