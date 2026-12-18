import { Plus, AlertTriangle, CheckCircle, XCircle, Clock, TrendingUp, Package, Globe, ClipboardCheck } from 'lucide-react'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { GitCompare } from 'lucide-react'

const stats = [
  { label: '总域名', value: '24', icon: Globe, color: 'text-blue-600', bg: 'bg-blue-50' },
  { label: '产品库', value: '18', icon: Package, color: 'text-purple-600', bg: 'bg-purple-50' },
  { label: '进行中项目', value: '3', icon: Clock, color: 'text-warning-600', bg: 'bg-warning-50' },
  { label: '待评审', value: '2', icon: ClipboardCheck, color: 'text-brand-600', bg: 'bg-brand-50' },
  { label: '已上线', value: '5', icon: CheckCircle, color: 'text-green-600', bg: 'bg-green-50' },
  { label: '已淘汰', value: '8', icon: XCircle, color: 'text-danger-600', bg: 'bg-danger-50' },
]

const recentProjects = [
  { id: 1, name: 'Everclaw Pet Reviews', market: 'US', status: 'building', score: 86.5, product: 'Automatic Cat Litter Box', domain: 'everclaw.com' },
  { id: 2, name: 'DynMeow Tech', market: 'US', status: 'approved', score: 82.0, product: 'Smart Cat Feeder', domain: 'dynmeow.com' },
  { id: 3, name: 'RunTooBuy Guides', market: 'Global', status: 'research', score: 71.5, product: 'Budget Robot Vacuums', domain: 'runtoobuy.com' },
  { id: 4, name: 'FocusedNext', market: 'US', status: 'killed', score: 42.0, product: 'Pomodoro SaaS', domain: 'focusednext.com' },
  { id: 5, name: 'RealTimeWorld AI', market: 'Global', status: 'launched', score: 91.2, product: 'AI News Aggregator', domain: 'realtimeworld.ai' },
]

const statusConfig: Record<string, { label: string; icon: any; className: string }> = {
  idea: { label: '构想', icon: Clock, className: 'badge-neutral' },
  research: { label: '研究中', icon: Clock, className: 'badge-info' },
  approved: { label: '已批准', icon: CheckCircle, className: 'badge-success' },
  building: { label: '建设中', icon: Package, className: 'badge-warning' },
  launched: { label: '已上线', icon: TrendingUp, className: 'badge-success' },
  growth: { label: '增长期', icon: TrendingUp, className: 'badge-success' },
  scale: { label: '扩张期', icon: TrendingUp, className: 'badge-success' },
  hold: { label: '观察中', icon: AlertTriangle, className: 'badge-warning' },
  killed: { label: '已停止', icon: XCircle, className: 'badge-danger' },
}

export default function Dashboard() {
  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Dashboard</h1>
          <p className="text-text-secondary text-sm">SiteFactory 决策引擎概览</p>
        </div>
        <button className="btn-primary">
          <Plus size={16} /> 新建项目
        </button>
      </div>

      <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
        {stats.map((s, i) => (
          <Card key={i} className="p-4">
            <div className="flex items-start justify-between">
              <div>
                <p className="text-xs text-text-tertiary uppercase tracking-wide">{s.label}</p>
                <p className="text-2xl font-bold text-text-primary mt-1">{s.value}</p>
              </div>
              <div className={`p-2 rounded-lg ${s.bg}`}>
                <s.icon size={20} className={s.color} />
              </div>
            </div>
          </Card>
        ))}
      </div>

      <div className="grid lg:grid-cols-2 gap-6">
        <Card>
          <CardHeader>
            <h2 className="text-lg font-semibold">最近项目</h2>
          </CardHeader>
          <CardBody className="p-0">
            <div className="table-container">
              <table className="table">
                <thead>
                  <tr>
                    <th>项目</th>
                    <th>市场</th>
                    <th className="w-28">状态</th>
                    <th className="w-24">评分</th>
                    <th className="w-40">产品</th>
                    <th className="w-40">域名</th>
                  </tr>
                </thead>
                <tbody>
                  {recentProjects.map((p) => {
                    const sc = statusConfig[p.status]
                    return (
                      <tr key={p.id}>
                        <td className="font-medium">{p.name}</td>
                        <td>{p.market}</td>
                        <td><Badge className={sc.className}><sc.icon size={10} className="mr-1" />{sc.label}</Badge></td>
                        <td className="font-mono font-semibold">{p.score}</td>
                        <td className="text-text-secondary truncate max-w-[160px]">{p.product}</td>
                        <td className="font-mono text-text-secondary">{p.domain}</td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="text-lg font-semibold">快速操作</h2>
          </CardHeader>
          <CardBody className="space-y-3">
            <button className="btn-secondary w-full justify-start gap-3 p-3">
              <Package size={20} className="text-purple-600" />
              <div className="text-left">
                <p className="font-medium">发现新产品</p>
                <p className="text-xs text-text-tertiary">AI 选品 + 市场分析</p>
              </div>
            </button>
            <button className="btn-secondary w-full justify-start gap-3 p-3">
              <Globe size={20} className="text-blue-600" />
              <div className="text-left">
                <p className="font-medium">批量导入域名</p>
                <p className="text-xs text-text-tertiary">CSV 导入 + 自动语义分析</p>
              </div>
            </button>
            <button className="btn-secondary w-full justify-start gap-3 p-3">
              <GitCompare size={20} className="text-orange-600" />
              <div className="text-left">
                <p className="font-medium">运行匹配引擎</p>
                <p className="text-xs text-text-tertiary">产品 × 域名 组合矩阵</p>
              </div>
            </button>
            <button className="btn-secondary w-full justify-start gap-3 p-3">
              <ClipboardCheck size={20} className="text-brand-600" />
              <div className="text-left">
                <p className="font-medium">上站审核</p>
                <p className="text-xs text-text-tertiary">统一评分 + 硬性门槛</p>
              </div>
            </button>
          </CardBody>
        </Card>
      </div>
    </div>
  )
}