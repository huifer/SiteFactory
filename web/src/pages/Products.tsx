import { useEffect, useState } from 'react'
import { Plus, Search, Download, Upload, Edit, Trash2, Eye } from 'lucide-react'
import { api, type Product as APIProduct } from '../lib/api'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Button } from '../components/ui/Button'
import { Modal } from '../components/ui/Modal'

const mockProducts = [
  { id: 1, name: 'Automatic Cat Litter Box', category: 'Pet Supplies', market: 'US', model: 'Affiliate', price: '$200-600', commission: '8%', status: 'researched', keywords: 'auto cat litter, self cleaning', score: 88 },
  { id: 2, name: 'Smart Cat Feeder', category: 'Pet Tech', market: 'US', model: 'Affiliate', price: '$80-150', commission: '6%', status: 'approved', keywords: 'auto cat feeder, wifi feeder', score: 82 },
  { id: 3, name: 'Budget Robot Vacuum', category: 'Home Appliances', market: 'Global', model: 'Affiliate', price: '$150-400', commission: '4%', status: 'candidate', keywords: 'robot vacuum, cheap robot vacuum', score: 71 },
  { id: 4, name: 'Pomodoro SaaS', category: 'Productivity', market: 'US', model: 'SaaS', price: '$5/mo', commission: 'N/A', status: 'rejected', keywords: 'pomodoro timer, focus app', score: 42 },
  { id: 5, name: 'AI News Aggregator', category: 'Tech', market: 'Global', model: 'Advertising', price: 'Free', commission: 'N/A', status: 'approved', keywords: 'ai news, tech news aggregator', score: 91 },
]

const statusConfig: Record<string, { label: string; className: string }> = {
  candidate: { label: '候选', className: 'badge-neutral' },
  researched: { label: '已研究', className: 'badge-info' },
  approved: { label: '已批准', className: 'badge-success' },
  rejected: { label: '已拒绝', className: 'badge-danger' },
}

export default function Products() {
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('all')
  const [showModal, setShowModal] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [products, setProducts] = useState(mockProducts)
  const [apiError, setApiError] = useState('')

  useEffect(() => {
    api.listProducts().then((items: APIProduct[]) => {
      if (items.length > 0) setProducts(items.map(item => ({ ...item, market: item.target_market, model: item.business_model, price: '-', commission: item.commission_pct ? `${item.commission_pct}%` : '-', keywords: item.keywords, score: 0 })))
    }).catch((error: Error) => setApiError(error.message))
  }, [])

  const filtered = products.filter(p => {
    const matchesSearch = p.name.toLowerCase().includes(search.toLowerCase()) ||
      p.category.toLowerCase().includes(search.toLowerCase())
    const matchesStatus = statusFilter === 'all' || p.status === statusFilter
    return matchesSearch && matchesStatus
  })

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Product Discovery</h1>
          <p className="text-text-secondary text-sm">选品库、市场研究、产品评分</p>
          {apiError && <p className="text-xs text-warning-600 mt-1">API 暂不可用，当前显示本地演示数据：{apiError}</p>}
        </div>
        <Button onClick={() => { setEditing(null); setShowModal(true); }}>
          <Plus size={16} /> 新增产品
        </Button>
      </div>

      <Card>
        <CardHeader className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 p-4">
          <div className="flex flex-col sm:flex-row gap-3 w-full sm:w-auto">
            <div className="relative flex-1 max-w-md">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-text-tertiary" size={16} />
              <Input
                placeholder="搜索产品名称、类别、关键词..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="pl-9"
              />
            </div>
            <Select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              options={[
                { value: 'all', label: '全部状态' },
                { value: 'candidate', label: '候选' },
                { value: 'researched', label: '已研究' },
                { value: 'approved', label: '已批准' },
                { value: 'rejected', label: '已拒绝' },
              ]}
              className="w-40"
            />
            <div className="flex gap-2">
              <Button variant="secondary"><Download size={16} /> 导出 CSV</Button>
              <Button variant="secondary"><Upload size={16} /> 批量导入</Button>
            </div>
          </div>
        </CardHeader>
        <CardBody className="p-0">
          <div className="table-container">
            <table className="table">
              <thead>
                <tr>
                  <th>产品</th>
                  <th className="w-36">类别</th>
                  <th className="w-24">市场</th>
                  <th className="w-28">商业模式</th>
                  <th className="w-28">价格区间</th>
                  <th className="w-24">佣金</th>
                  <th className="w-28">状态</th>
                  <th className="w-20">评分</th>
                  <th className="w-48">核心关键词</th>
                  <th className="w-48">操作</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map(p => {
                  const sc = statusConfig[p.status]
                  return (
                    <tr key={p.id}>
                      <td className="font-medium">{p.name}</td>
                      <td><Badge variant="info" className="text-xs">{p.category}</Badge></td>
                      <td>{p.market}</td>
                      <td><Badge variant="neutral" className="text-xs">{p.model}</Badge></td>
                      <td className="font-mono text-text-secondary">{p.price}</td>
                      <td className="font-mono">{p.commission}</td>
                      <td><Badge className={sc.className}>{sc.label}</Badge></td>
                      <td className="font-mono font-semibold text-brand-600">{p.score}</td>
                      <td className="text-text-secondary truncate max-w-[180px]">{p.keywords}</td>
                      <td>
                        <div className="flex items-center gap-1">
                          <button className="p-1.5 rounded hover:bg-surface-tertiary text-text-secondary" title="查看"><Eye size={14} /></button>
                          <button className="p-1.5 rounded hover:bg-surface-tertiary text-text-secondary" title="编辑" onClick={() => { setEditing(p); setShowModal(true); }}><Edit size={14} /></button>
                          <button className="p-1.5 rounded hover:bg-surface-tertiary text-danger-500" title="删除"><Trash2 size={14} /></button>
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

      <ProductModal show={showModal} onClose={() => setShowModal(false)} product={editing} />
    </div>
  )
}

function ProductModal({ show, onClose, product }: any) {
  const [form, setForm] = useState({
    name: '', category: '', market: 'US', model: 'Affiliate',
    price_low: '', price_high: '', commission_pct: '', business_model: 'Affiliate',
    keywords: '', target_users: '', core_need: '', data_source: 'manual'
  })

  if (!show) return null

  return (
    <Modal open={show} onClose={onClose} title={product ? '编辑产品' : '新增产品'} size="lg">
      <div className="grid gap-4 md:grid-cols-2">
        <div className="md:col-span-2">
          <label className="label">产品名称 *</label>
          <Input value={form.name} onChange={e => setForm({...form, name: e.target.value})} placeholder="例如：Automatic Cat Litter Box" />
        </div>
        <div>
          <label className="label">类别</label>
          <Input value={form.category} onChange={e => setForm({...form, category: e.target.value})} placeholder="Pet Supplies" />
        </div>
        <div>
          <label className="label">目标市场</label>
          <Select value={form.market} onChange={e => setForm({...form, market: e.target.value})}
            options={[{value:'US',label:'美国'},{value:'DE',label:'德国'},{value:'UK',label:'英国'},{value:'Global',label:'全球'}]} />
        </div>
        <div>
          <label className="label">商业模式</label>
          <Select value={form.model} onChange={e => setForm({...form, model: e.target.value})}
            options={[{value:'Affiliate',label:'Affiliate'},{value:'Own product',label:'自有产品'},{value:'SaaS',label:'SaaS'},{value:'Advertising',label:'广告'}]} />
        </div>
        <div>
          <label className="label">价格下限 (USD)</label>
          <Input type="number" value={form.price_low} onChange={e => setForm({...form, price_low: e.target.value})} placeholder="200" />
        </div>
        <div>
          <label className="label">价格上限 (USD)</label>
          <Input type="number" value={form.price_high} onChange={e => setForm({...form, price_high: e.target.value})} placeholder="600" />
        </div>
        <div>
          <label className="label">佣金比例 (%)</label>
          <Input type="number" step="0.1" value={form.commission_pct} onChange={e => setForm({...form, commission_pct: e.target.value})} placeholder="8" />
        </div>
        <div>
          <label className="label">变现模式</label>
          <Select value={form.business_model} onChange={e => setForm({...form, business_model: e.target.value})}
            options={[{value:'Affiliate',label:'Affiliate'},{value:'Own product',label:'自有产品'},{value:'SaaS',label:'SaaS'},{value:'Lead Gen',label:'Lead Gen'},{value:'Advertising',label:'广告'}]} />
        </div>
        <div className="md:col-span-2">
          <label className="label">目标用户</label>
          <Input value={form.target_users} onChange={e => setForm({...form, target_users: e.target.value})} placeholder="Cat Owners" />
        </div>
        <div className="md:col-span-2">
          <label className="label">核心需求</label>
          <Input value={form.core_need} onChange={e => setForm({...form, core_need: e.target.value})} placeholder="Automatic Cleaning" />
        </div>
        <div className="md:col-span-2">
          <label className="label">关键词 (逗号分隔)</label>
          <Input value={form.keywords} onChange={e => setForm({...form, keywords: e.target.value})} placeholder="automatic cat litter box, self cleaning litter box" />
        </div>
        <div>
          <label className="label">数据来源</label>
          <Select value={form.data_source} onChange={e => setForm({...form, data_source: e.target.value})}
            options={[{value:'manual',label:'手动'},{value:'keyword_api',label:'Keyword API'},{value:'gsc',label:'GSC'},{value:'amazon',label:'Amazon'}]} />
        </div>
      </div>
      <div className="flex justify-end gap-3 mt-6 pt-4 border-t border-border-default">
        <Button variant="secondary" onClick={onClose}>取消</Button>
        <Button onClick={() => { console.log('save', form); onClose(); }}>保存</Button>
      </div>
    </Modal>
  )
}