import { useState } from 'react'
import { BrowserRouter, Routes, Route, Navigate, Outlet } from 'react-router-dom'
import { LayoutDashboard, Package, Globe, GitCompare, ClipboardCheck, Bot, Settings } from 'lucide-react'
import Sidebar from './components/Sidebar'
import Header from './components/Header'
import Dashboard from './pages/Dashboard'
import Products from './pages/Products'
import Domains from './pages/Domains'
import Matching from './pages/Matching'
import Evaluation from './pages/Evaluation'
import AIWorkspace from './pages/AIWorkspace'
import SettingsPage from './pages/Settings'

export interface NavigationItem {
  path: string
  label: string
  icon: any
  desc: string
}

const navigation: NavigationItem[] = [
  { path: '/', label: 'Dashboard', icon: LayoutDashboard, desc: '全部项目、待审核、已上线、淘汰项目' },
  { path: '/products', label: 'Product Discovery', icon: Package, desc: '产品发现、选品库、市场研究' },
  { path: '/domains', label: 'Domain Assets', icon: Globe, desc: '域名导入、管理、自动匹配' },
  { path: '/matching', label: 'Matching Engine', icon: GitCompare, desc: '产品 × 域名组合矩阵' },
  { path: '/evaluation', label: 'Site Evaluation', icon: ClipboardCheck, desc: '统一规则、评分、上站审核' },
  { path: '/ai-workspace', label: 'AI Workspace', icon: Bot, desc: 'Pi 任务与执行记录' },
  { path: '/settings', label: 'Rules & Settings', icon: Settings, desc: '权重、硬门槛、API、模型配置' },
]

function Layout() {
  const [collapsed, setCollapsed] = useState(false)
  return (
    <div className="flex h-screen bg-surface-secondary">
      <Sidebar navigation={navigation} collapsed={collapsed} onToggle={setCollapsed} />
      <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
        <Header collapsed={collapsed} onToggle={setCollapsed} />
        <main className="flex-1 overflow-auto p-4 md:p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<Dashboard />} />
          <Route path="products" element={<Products />} />
          <Route path="domains" element={<Domains />} />
          <Route path="matching" element={<Matching />} />
          <Route path="evaluation" element={<Evaluation />} />
          <Route path="ai-workspace" element={<AIWorkspace />} />
          <Route path="settings" element={<SettingsPage />} />
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App