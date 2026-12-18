import { ChevronLeft, ChevronRight } from 'lucide-react'
import type { NavigationItem } from '../App'

interface SidebarProps {
  navigation: NavigationItem[]
  collapsed: boolean
  onToggle: (v: boolean) => void
}

export default function Sidebar({ navigation, collapsed, onToggle }: SidebarProps) {
  return (
    <aside
      className={`flex flex-col bg-surface-primary border-r border-border-default transition-all duration-200 ${
        collapsed ? 'w-16' : 'w-64'
      }`}
    >
      <div className="flex items-center justify-between h-14 px-3 border-b border-border-default">
        {!collapsed && (
          <span className="font-semibold text-brand-600 flex items-center gap-2">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <rect x="3" y="3" width="18" height="18" rx="2"/>
              <path d="M9 9h6v6H9z"/>
            </svg>
            SiteFactory
          </span>
        )}
        <button
          onClick={() => onToggle(!collapsed)}
          className="p-1 rounded hover:bg-surface-tertiary text-text-secondary"
          aria-label={collapsed ? '展开侧边栏' : '折叠侧边栏'}
        >
          {collapsed ? <ChevronRight size={18} /> : <ChevronLeft size={18} />}
        </button>
      </div>

      <nav className="flex-1 overflow-y-auto p-3 space-y-1" role="navigation" aria-label="主导航">
        {navigation.map((item) => (
          <a
            key={item.path}
            href={item.path}
            className={`sidebar-link ${collapsed ? 'justify-center' : ''}`}
            title={collapsed ? item.label : undefined}
          >
            <item.icon size={18} className="flex-shrink-0" />
            {!collapsed && (
              <div className="flex-1 text-left min-w-0">
                <div className="font-medium truncate">{item.label}</div>
                <div className="text-xs text-text-tertiary truncate">{item.desc}</div>
              </div>
            )}
          </a>
        ))}
      </nav>

      <div className="p-3 border-t border-border-default" style={{ display: collapsed ? 'none' : 'block' }}>
        <div className="text-xs text-text-tertiary text-center">
          v0.1.0 · Local-first
        </div>
      </div>
    </aside>
  )
}