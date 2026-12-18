import { useState } from 'react'
import { Search, Download, FileText, AlertTriangle, CheckCircle, XCircle, Plus, ArrowRight } from 'lucide-react'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Button } from '../components/ui/Button'
import { Modal } from '../components/ui/Modal'
import { Progress } from '../components/ui/Progress'

const mockEvaluations = [
  { id: 1, project: 'Everclaw Pet Reviews', product: 'Automatic Cat Litter Box', domain: 'everclaw.com', pScore: 88.4, dScore: 94, sScore: 94.5, final: 91.2, verdict: 'GO', status: 'launched', gates: 0, warns: 0, date: '2026-01-10' },
  { id: 2, project: 'DynMeow Tech', product: 'Smart Cat Feeder', domain: 'dynmeow.com', pScore: 82.0, dScore: 89, sScore: 85.0, final: 84.5, verdict: 'GO', status: 'approved', gates: 0, warns: 1, date: '2026-01-12' },
  { id: 3, project: 'RunTooBuy Guides', product: 'Budget Robot Vacuum', domain: 'runtoobuy.com', pScore: 71.5, dScore: 65, sScore: 70.0, final: 69.2, verdict: 'CONDITIONAL', status: 'research', gates: 0, warns: 2, date: '2026-01-14' },
  { id: 4, project: 'FocusedNext', product: 'Pomodoro SaaS', domain: 'focusednext.com', pScore: 42.0, dScore: 82, sScore: 55.0, final: 54.1, verdict: 'NO_GO', status: 'killed', gates: 2, warns: 1, date: '2026-01-08' },
  { id: 5, project: 'RealTimeWorld AI', product: 'AI News Aggregator', domain: 'realtimeworld.ai', pScore: 91.0, dScore: 95, sScore: 92.0, final: 92.3, verdict: 'GO', status: 'launched', gates: 0, warns: 0, date: '2026-01-05' },
]

const verdictConfig = {
  GO: { label: '通过', className: 'badge-success', icon: CheckCircle },
  CONDITIONAL: { label: '有条件', className: 'badge-warning', icon: AlertTriangle },
  NO_GO: { label: '不通过', className: 'badge-danger', icon: XCircle },
}

const statusConfig = {
  idea: { label: '构想', className: 'badge-neutral' },
  research: { label: '研究中', className: 'badge-info' },
  approved: { label: '已批准', className: 'badge-success' },
  building: { label: '建设中', className: 'badge-warning' },
  launched: { label: '已上线', className: 'badge-success' },
  killed: { label: '已停止', className: 'badge-danger' },
}

export default function Evaluation() {
  const [search, setSearch] = useState('')
  const [verdictFilter, setVerdictFilter] = useState('all')
  const [showDetail, setShowDetail] = useState<any>(null)

  const filtered = mockEvaluations.filter(e => {
    const matchesSearch = e.project.toLowerCase().includes(search.toLowerCase()) ||
      e.product.toLowerCase().includes(search.toLowerCase()) ||
      e.domain.toLowerCase().includes(search.toLowerCase())
    const matchesVerdict = verdictFilter === 'all' || e.verdict === verdictFilter
    return matchesSearch && matchesVerdict
  })

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Site Evaluation</h1>
          <p className="text-text-secondary text-sm">统一上站审核 · 评分明细 · 硬性门槛裁决</p>
        </div>
        <div className="flex gap-2">
          <Button variant="secondary"><Download size={16} /> 批量导出报告</Button>
          <Button><Plus size={16} /> 新建评审</Button>
        </div>
      </div>

      <Card>
        <CardHeader className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 p-4">
          <div className="flex flex-col sm:flex-row gap-3 w-full sm:w-auto">
            <div className="relative flex-1 max-w-md">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-text-tertiary" size={16} />
              <Input placeholder="搜索项目、产品、域名..." value={search} onChange={e => setSearch(e.target.value)} className="pl-9" />
            </div>
            <Select value={verdictFilter} onChange={e => setVerdictFilter(e.target.value)} options={[
              {value:'all',label:'全部结论'},{value:'GO',label:'通过'},{value:'CONDITIONAL',label:'有条件'},{value:'NO_GO',label:'不通过'}]} className="w-40" />
          </div>
        </CardHeader>
        <CardBody className="p-0">
          <div className="table-container">
            <table className="table">
              <thead>
                <tr>
                  <th>项目</th>
                  <th className="w-40">产品</th>
                  <th className="w-36">域名</th>
                  <th className="w-24">产品分</th>
                  <th className="w-24">域名分</th>
                  <th className="w-24">站点分</th>
                  <th className="w-28">综合分</th>
                  <th className="w-28">结论</th>
                  <th className="w-28">状态</th>
                  <th className="w-28">门槛</th>
                  <th className="w-28">日期</th>
                  <th className="w-36">操作</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map(e => {
                  const vc = verdictConfig[e.verdict as keyof typeof verdictConfig]
                  const sc = statusConfig[e.status as keyof typeof statusConfig]
                  return (
                    <tr key={e.id} className="cursor-pointer hover:bg-brand-50/50" onClick={() => setShowDetail(e)}>
                      <td className="font-medium">{e.project}</td>
                      <td className="text-text-secondary truncate max-w-[160px]">{e.product}</td>
                      <td className="font-mono">{e.domain}</td>
                      <td className="font-mono font-semibold text-brand-600">{e.pScore}</td>
                      <td className="font-mono font-semibold text-blue-600">{e.dScore}</td>
                      <td className="font-mono font-semibold text-purple-600">{e.sScore}</td>
                      <td className="font-mono font-bold text-xl text-text-primary">{e.final}</td>
                      <td><Badge className={vc.className}><vc.icon size={10} className="mr-1" />{vc.label}</Badge></td>
                      <td><Badge className={sc.className}>{sc.label}</Badge></td>
                      <td className="font-mono text-text-secondary">{e.gates}B / {e.warns}W</td>
                      <td>{e.date}</td>
                      <td>
                        <div className="flex items-center gap-1">
                          <Button variant="ghost" size="sm" onClick={(ev)=>{ev.stopPropagation();setShowDetail(e)}}>详情</Button>
                          <Button variant="ghost" size="sm"><FileText size={14} /></Button>
                        </div>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        </CardBody>
      </Card>

      <EvaluationDetailModal show={!!showDetail} onClose={() => setShowDetail(null)} evaluation={showDetail} />
    </div>
  )
}

function EvaluationDetailModal({ show, onClose, evaluation }: any) {
  if (!show || !evaluation) return null

  const vc = verdictConfig[evaluation.verdict as keyof typeof verdictConfig]
  const dimensions = [
    { name: '商业价值', weight: 20, score: 86 },
    { name: '搜索需求', weight: 20, score: 88 },
    { name: '竞争难度', weight: 15, score: 83 },
    { name: '产品可行性', weight: 15, score: 80 },
    { name: '内容扩展性', weight: 10, score: 85 },
    { name: '市场空间', weight: 10, score: 75 },
    { name: '收益可行性', weight: 10, score: 70 },
  ]

  return (
    <Modal open={show} onClose={onClose} title={`评审详情: ${evaluation.project}`} size="xl">
      <div className="space-y-6">
        <div className="grid gap-4 md:grid-cols-4">
          <ScoreCard label="Product Score" value={evaluation.pScore} color="text-brand-600" />
          <ScoreCard label="Domain Score" value={evaluation.dScore} color="text-blue-600" />
          <ScoreCard label="Site Score" value={evaluation.sScore} color="text-purple-600" />
          <ScoreCard label="Final Score" value={evaluation.final} color="text-text-primary" large />
        </div>

        <div className="flex items-center gap-3 p-4 bg-surface-secondary rounded-lg">
          <Badge className={vc.className}><vc.icon size={12} className="mr-1" />{vc.label}</Badge>
          <span className="text-sm text-text-secondary">规则版本: rules-v1-a1b2c3d4 | 评审时间: {evaluation.date} 14:30</span>
        </div>

        <div className="grid gap-6 md:grid-cols-2">
          <Card>
            <CardHeader><h3 className="font-semibold">Product Score 维度明细</h3></CardHeader>
            <CardBody>
              <div className="space-y-3">
                {dimensions.map(d => (
                  <Progress key={d.name} label={d.name} value={d.score} weight={d.weight} />
                ))}
              </div>
            </CardBody>
          </Card>

          <Card>
            <CardHeader><h3 className="font-semibold">硬性门槛检查</h3></CardHeader>
            <CardBody>
              <div className="space-y-2">
                <GateRow label="有明确产品/用户需求" status="PASS" severity="BLOCK" detail="项目已关联产品: Automatic Cat Litter Box" />
                <GateRow label="有可行商业模式" status="PASS" severity="BLOCK" detail="商业模式: Affiliate" />
                <GateRow label="域名已注册且自有可控" status="PASS" severity="BLOCK" detail="域名自有且已注册" />
                <GateRow label="无重大商标冲突" status="PASS" severity="BLOCK" detail="无商标风险标记" />
                <GateRow label="无历史垃圾站风险" status="PASS" severity="WARN" detail="历史状态: clean" />
                <GateRow label="无严重拼写歧义" status="PASS" severity="WARN" detail="拼写分: 90" />
                <GateRow label="域名与目标市场/语言匹配" status="PASS" severity="WARN" detail="市场匹配: Global → US" />
                <GateRow label="关键词数据存在" status="PASS" severity="BLOCK" detail="存在 VERIFIED 搜索量证据" />
              </div>
            </CardBody>
          </Card>
        </div>

        <div className="flex justify-end gap-3 pt-4 border-t border-border-default">
          <Button variant="secondary" onClick={onClose}>关闭</Button>
          <Button variant="secondary"><FileText size={16} /> 导出 Markdown</Button>
          <Button variant="secondary"><FileText size={16} /> 导出 JSON</Button>
          {evaluation.verdict === 'GO' && <Button><ArrowRight size={16} /> 生成规划包</Button>}
        </div>
      </div>
    </Modal>
  )
}

function ScoreCard({ label, value, color, large }: any) {
  return (
    <Card className="p-4 text-center">
      <p className="text-xs text-text-tertiary uppercase tracking-wide">{label}</p>
      <p className={`font-bold ${large ? 'text-4xl' : 'text-3xl'} mt-1 ${color}`}>{value}</p>
    </Card>
  )
}

function GateRow({ label, status, severity, detail }: any) {
  const statusColor = status === 'PASS' ? 'text-green-600' : status === 'FAIL' ? 'text-danger-500' : 'text-warning-600'
  const severityBadge = severity === 'BLOCK' ? <Badge variant="danger" className="text-xs">BLOCK</Badge> : <Badge variant="warning" className="text-xs">WARN</Badge>
  return (
    <div className="flex items-center justify-between p-2 bg-surface-secondary rounded-lg">
      <div className="flex-1 min-w-0">
        <p className="text-sm font-medium truncate">{label}</p>
        <p className="text-xs text-text-tertiary truncate">{detail}</p>
      </div>
      <div className="flex items-center gap-2 ml-4">
        <span className={`font-mono font-semibold ${statusColor}`}>{status}</span>
        {severityBadge}
      </div>
    </div>
  )
}