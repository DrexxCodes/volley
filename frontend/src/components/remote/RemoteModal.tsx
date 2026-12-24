import { useState } from 'react'
import { cloudStore } from '../../store/cloud'
import { useStore } from '../../store/createStore'
import { Tabs } from '../common/Tabs'
import { Modal } from '../modals/Modal'
import { AccountTab } from './AccountTab'
import { RegionsTab } from './RegionsTab'
import { TunnelTab } from './TunnelTab'

type TabId = 'tunnel' | 'regions' | 'account'

// Remote: share a local server through a public address, test from other
// regions and manage the optional Volley account. The rest of Volley never
// depends on it.
export function RemoteModal({ onClose, tab = 'tunnel' }: { onClose: () => void; tab?: TabId }) {
  const linked = useStore(cloudStore, (s) => s.status.linked)
  const [active, setActive] = useState<TabId>(linked ? tab : 'account')
  return (
    <Modal title="Remote" onClose={onClose} width={820} className="modal-tall">
      <Tabs
        tabs={[
          { id: 'tunnel', label: 'Tunnel' },
          { id: 'regions', label: 'Test from regions' },
          { id: 'account', label: 'Account' },
        ]}
        active={active}
        onChange={(id) => setActive(id as TabId)}
      />
      <div className="remote-body">
        {active === 'tunnel' && <TunnelTab goAccount={() => setActive('account')} />}
        {active === 'regions' && <RegionsTab goAccount={() => setActive('account')} />}
        {active === 'account' && <AccountTab />}
      </div>
    </Modal>
  )
}
