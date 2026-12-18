import { Search, Bell, Settings, User, Menu } from 'lucide-react'

interface HeaderProps {
  collapsed: boolean
  onToggle: (v: boolean) => void
}

export default function Header({ collapsed, onToggle }: HeaderProps) {
  return (
    <header className="h-14 flex items-center justify-between px-4 border-b border-border-default bg-surface-primary sticky top-0 z-10">
      <div className="flex items-center gap-4">
        <button
          onClick={() => onToggle(!collapsed)}
          className="p-1.5 rounded-lg hover:bg-surface-tertiary text-text-secondary lg:hidden"
          aria-label="切换侧边栏"
        >
          <Menu size={20} />
        </button>
        <div className="relative hidden sm:block w-72 max-w-xs">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-text-tertiary" size={16} />
          <input
            type="search"
            placeholder="搜索项目、产品、域名..."
            className="input pl-9 pr-3 py-1.5 text-xs"
            aria-label="全局搜索"
          />
        </div>
      </div>

      <div className="flex items-center gap-2">
        <button className="p-2 rounded-lg hover:bg-surface-tertiary text-text-secondary" aria-label="通知">
          <Bell size={20} />
        </button>
        <button className="p-2 rounded-lg hover:bg-surface-tertiary text-text-secondary" aria-label="设置">
          <Settings size={20} />
        </button>
        <div className="flex items-center gap-2 pl-2 border-l border-border-default ml-2">
          <div className="w-8 h-8 rounded-full bg-brand-100 flex items-center justify-center">
            <User size={16} className="text-brand-600" />
          </div>
          <span className="text-sm font-medium hidden sm:block">Admin</span>
        </div>
      </div>
    </header>
  )
}