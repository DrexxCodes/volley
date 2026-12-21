import { useStore } from '../../store/createStore'
import { workspaceStore } from '../../store/workspace'
import { shortenPath } from '../../utils/format'
import iconUrl from '../../assets/volley-icon.svg'

export function Footer() {
  const settings = useStore(workspaceStore, (s) => s.settings)
  const envs = useStore(workspaceStore, (s) => s.environments)
  const info = useStore(workspaceStore, (s) => s.appInfo)
  const dir = settings.workspaceDir || info?.workspaceDir || ''
  const env = envs.find((e) => e.id === settings.activeEnvironment)
  return (
    <footer className="footer">
      <div className="footer-left">
        <span title={dir}>{dir ? shortenPath(dir, 46) : 'No workspace'}</span>
        <span className="footer-sep" aria-hidden="true">|</span>
        <span>Env: {env ? env.name : 'none'}</span>
      </div>
      <div className="footer-center">
        <img src={iconUrl} width={12} height={12} alt="" />
        <span>Developed by Drexx Technologies</span>
      </div>
      <div className="footer-right">{info ? 'v' + info.version : ''}</div>
    </footer>
  )
}
