import { useEffect, useState } from 'react'
import { Search, Download, AlertTriangle, CheckCircle, XCircle, ArrowRight } from 'lucide-react'
import { api, type EvaluationRow } from '../lib/api'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Button } from '../components/ui/Button'
import { Modal } from '../components/ui/Modal'
import { Progress } from '../components/ui/Progress'

interface EvaluationDetail extends EvaluationRow {
  detail: string
}

interface ScoreDimension {
  id: string
  weight: number
  score: number
  status: string
  metrics: Array<{ id: string; label: string; raw: number | null; score: number; weight: number; status: string }>
}

interface GateResult {
  id: string
  label: string
  severity: string
  status: string
  detail: string
}

interface ParsedDetail {
  decision?: string
  reasons?: string[] | null
  product?: { score: number; dimensions?: ScoreDimension[]; missing?: string[]; status?: string }
  domain?: { score: number; dimensions?: ScoreDimension[]; missing?: string[]; status?: string }
  site?: { score: number; dimensions?: ScoreDimension[]; missing?: string[]; status?: string }
  gates?: GateResult[]
}

const verdictConfig = {
  GO: { label: '通过', className: 'badge-success', icon: CheckCircle },
  CONDITIONAL: { label: '有条件', className: 'badge-warning', icon: AlertTriangle },
  NO_GO: { label: '不通过', className: 'badge-danger', icon: XCircle },
}

const statusConfig: Record<string, { label: string; className: string }> = {
  idea: { label: '构想', className: 'badge-neutral' },
  research: { label: '研究中', className: 'badge-info' },
  approved: { label: '已批准', className: 'badge-success' },
  building: { label: '建设中', className: 'badge-warning' },
  launched: { label: '已上线', className: 'badge-success' },
  growth: { label: '增长中', className: 'badge-success' },
  scale: { label: '规模化', className: 'badge-success' },
  hold: { label: '搁置', className: 'badge-warning' },
  killed: { label: '已停止', className: 'badge-danger' },
}

function parseDetail(raw: string): ParsedDetail {
  try {
    return JSON.parse(raw)
  } catch {
    return {}
  }
}

export default function Evaluation() {
  const [search, setSearch] = useState('')
  const [verdictFilter, setVerdictFilter] = useState('all')
  const [showDetail, setShowDetail] = useState<EvaluationDetail | null>(null)
  const [evaluations, setEvaluations] = useState<EvaluationRow[]>([])
  const [apiError, setApiError] = useState('')

  useEffect(() => {
    api.listEvaluations().then((items: EvaluationRow[]) => { setEvaluations(items); setApiError('') }).catch((error: Error) => setApiError(error.message))
  }, [])

  const openDetail = async (row: EvaluationRow) => {
    try {
      const full = await api.evaluationDetail(row.id)
      setShowDetail(full as EvaluationDetail)
    } catch (error) {
      setApiError((error as Error).message)
    }
  }

  const filtered = evaluations.filter(e => {
    const matchesSearch = e.project_name.toLowerCase().includes(search.toLowerCase())
    const matchesVerdict = verdictFilter === 'all' || e.verdict === verdictFilter
    return matchesSearch && matchesVerdict
  })

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Site Evaluation</h1>
          <p className="text-text-secondary text-sm">统一上站审核 · 评分明细 · 硬性门槛裁决（全部来自存储的确定性评估记录）</p>
          {apiError && <p className="text-xs text-warning-600 mt-1">API 暂不可用：{apiError}</p>}
        </div>
        <div className="flex gap-2">
          <Button variant="secondary" onClick={() => api.listEvaluations().then(setEvaluations).catch((e: Error) => setApiError(e.message))}><Download size={16} /> 刷新</Button>
        </div>
      </div>

      <Card>
        <CardHeader className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 p-4">
          <div className="flex flex-col sm:flex-row gap-3 w-full sm:w-auto">
            <div className="relative flex-1 max-w-md">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-text-tertiary" size={16} />
              <Input placeholder="搜索项目..." value={search} onChange={e => setSearch(e.target.value)} className="pl-9" />
            </div>
            <Select value={verdictFilter} onChange={e => setVerdictFilter(e.target.value)} options={[
              {value:'all',label:'全部结论'},{value:'GO',label:'通过'},{value:'CONDITIONAL',label:'有条件'},{value:'NO_GO',label:'不通过'}]} className="w-40" />
          </div>
        </CardHeader>
        <CardBody className="p-0">
          {filtered.length === 0 ? (
            <div className="p-8 text-center text-text-tertiary text-sm">
              {evaluations.length === 0 ? '暂无评估记录。运行 CLI：sitefactory eval --project ID --product ID --domain ID' : '没有匹配的评估记录'}
            </div>
          ) : (
          <div className="table-container">
            <table className="table">
              <thead>
                <tr>
                  <th>项目</th>
                  <th className="w-24">产品分</th>
                  <th className="w-24">域名分</th>
                  <th className="w-24">站点分</th>
                  <th className="w-28">综合分</th>
                  <th className="w-28">结论</th>
                  <th className="w-28">状态</th>
                  <th className="w-36">日期</th>
                  <th className="w-24">操作</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map(e => {
                  const vc = verdictConfig[e.verdict as keyof typeof verdictConfig] ?? { label: e.verdict, className: 'badge-neutral', icon: AlertTriangle }
                  const sc = statusConfig[e.project_status] ?? { label: e.project_status, className: 'badge-neutral' }
                  return (
                    <tr key={e.id} className="cursor-pointer hover:bg-brand-50/50" onClick={() => openDetail(e)}>
                      <td className="font-medium">{e.project_name}</td>
                      <td className="font-mono font-semibold text-brand-600">{e.product_score}</td>
                      <td className="font-mono font-semibold text-blue-600">{e.domain_score}</td>
                      <td className="font-mono font-semibold text-purple-600">{e.site_score}</td>
                      <td className="font-mono font-bold text-xl text-text-primary">{e.final_score}</td>
                      <td><Badge className={vc.className}><vc.icon size={10} className="mr-1" />{vc.label}</Badge></td>
                      <td><Badge className={sc.className}>{sc.label}</Badge></td>
                      <td>{e.created_at.slice(0, 10)}</td>
                      <td>
                        <div className="flex items-center gap-1">
                          <Button variant="ghost" size="sm" onClick={(ev)=>{ev.stopPropagation();openDetail(e)}}>详情</Button>
                        </div>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
          )}
        </CardBody>
      </Card>

      <EvaluationDetailModal show={!!showDetail} onClose={() => setShowDetail(null)} evaluation={showDetail} />
    </div>
  )
}

function EvaluationDetailModal({ show, onClose, evaluation }: { show: boolean; onClose: () => void; evaluation: EvaluationDetail | null }) {
  if (!show || !evaluation) return null
  const parsed = parseDetail(evaluation.detail)
  const vc = verdictConfig[evaluation.verdict as keyof typeof verdictConfig] ?? { label: evaluation.verdict, className: 'badge-neutral', icon: AlertTriangle }

  return (
    <Modal open={show} onClose={onClose} title={`评审详情: ${evaluation.project_name}`} size="xl">
      <div className="space-y-6">
        <div className="grid gap-4 md:grid-cols-4">
          <ScoreCard label="Product Score" value={evaluation.product_score} color="text-brand-600" />
          <ScoreCard label="Domain Score" value={evaluation.domain_score} color="text-blue-600" />
          <ScoreCard label="Site Score" value={evaluation.site_score} color="text-purple-600" />
          <ScoreCard label="Final Score" value={evaluation.final_score} color="text-text-primary" large />
        </div>

        <div className="flex items-center gap-3 p-4 bg-surface-secondary rounded-lg">
          <Badge className={vc.className}><vc.icon size={12} className="mr-1" />{vc.label}</Badge>
          <span className="text-sm text-text-secondary">规则版本: {evaluation.rules_version} | 评审时间: {evaluation.created_at}</span>
        </div>

        {(parsed.reasons ?? []).length > 0 && (
          <Card>
            <CardHeader><h3 className="font-semibold">裁决原因</h3></CardHeader>
            <CardBody>
              <ul className="space-y-1 text-sm text-text-secondary">
                {(parsed.reasons ?? []).map((r, i) => <li key={i}>{r}</li>)}
              </ul>
            </CardBody>
          </Card>
        )}

        <div className="grid gap-6 md:grid-cols-2">
          <DimensionCard title="Product Score 维度明细" section={parsed.product} />
          <DimensionCard title="Domain Score 维度明细" section={parsed.domain} />
        </div>

        <Card>
          <CardHeader><h3 className="font-semibold">硬性门槛检查</h3></CardHeader>
          <CardBody>
            <div className="space-y-2">
              {(parsed.gates ?? []).map(g => (
                <GateRow key={g.id} label={g.label} status={g.status} severity={g.severity} detail={g.detail} />
              ))}
              {(parsed.gates ?? []).length === 0 && <p className="text-sm text-text-tertiary">该评估记录未存储门槛明细（旧版本记录）</p>}
            </div>
          </CardBody>
        </Card>

        <div className="flex justify-end gap-3 pt-4 border-t border-border-default">
          <Button variant="secondary" onClick={onClose}>关闭</Button>
          {evaluation.verdict === 'GO' && <Button><ArrowRight size={16} /> 生成规划包</Button>}
        </div>
      </div>
    </Modal>
  )
}

function DimensionCard({ title, section }: { title: string; section?: ParsedDetail['product'] }) {
  const dimensions = section?.dimensions ?? []
  return (
    <Card>
      <CardHeader><h3 className="font-semibold">{title}</h3></CardHeader>
      <CardBody>
        {dimensions.length === 0 ? (
          <p className="text-sm text-text-tertiary">无维度明细</p>
        ) : (
          <div className="space-y-3">
            {dimensions.map(d => (
              <Progress key={d.id} label={d.id} value={d.score} weight={d.weight} />
            ))}
            {(section?.missing ?? []).length > 0 && (
              <p className="text-xs text-warning-600 pt-2">缺失指标（未编造）: {section!.missing!.join(', ')}</p>
            )}
          </div>
        )}
      </CardBody>
    </Card>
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