import { useEffect, useState } from 'react'
import { Plus, Search, Download, Upload, Edit, Trash2, Eye, Shield, AlertTriangle, CheckCircle, FileText } from 'lucide-react'
import { api, type Domain as APIDomain } from '../lib/api'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Button } from '../components/ui/Button'
import { Modal } from '../components/ui/Modal'

const mockDomains = [
  { id: 1, domain: 'everclaw.com', registered: true, ownership: 'owned', tld: '.com', original_use: '未使用', history: 'clean', trademark: false, market: 'Global', brand: 88, notes: '宠物品牌延展空间大' },
  { id: 2, domain: 'dynmeow.com', registered: true, ownership: 'owned', tld: '.com', original_use: '未使用', history: 'unchecked', trademark: false, market: 'Global', brand: 85, notes: '猫科技感强' },
  { id: 3, domain: 'runtoobuy.com', registered: true, ownership: 'owned', tld: '.com', original_use: '购物导航', history: 'clean', trademark: false, market: 'Global', brand: 70, notes: '通用购物类' },
  { id: 4, domain: 'tagme.cc', registered: true, ownership: 'owned', tld: '.cc', original_use: '工具站', history: 'unchecked', trademark: false, market: 'Global', brand: 60, notes: '标签/工具类' },
  { id: 5, domain: 'focusednext.com', registered: true, ownership: 'owned', tld: '.com', original_use: '效率工具', history: 'clean', trademark: false, market: 'US', brand: 75, notes: '专注/效率' },
  { id: 6, domain: 'realtimeworld.ai', registered: true, ownership: 'owned', tld: '.ai', original_use: 'AI资讯', history: 'unchecked', trademark: false, market: 'Global', brand: 80, notes: '实时世界/AI' },
  { id: 7, domain: 'coopolit.com', registered: false, ownership: 'none', tld: '.com', original_use: '', history: 'unchecked', trademark: false, market: 'Global', brand: 0, notes: '待分析' },
  { id: 8, domain: 'aboly.de', registered: false, ownership: 'none', tld: '.de', original_use: '', history: 'unchecked', trademark: false, market: 'DE', brand: 0, notes: '待分析' },
]

const ownershipLabels = { owned: '自有', registrar: '注册商', none: '未持有' }
const historyLabels = { clean: '干净', unchecked: '未检查', spam_risk: '垃圾风险', penalty: '被处罚' }

export default function Domains() {
  const [search, setSearch] = useState('')
  const [ownershipFilter, setOwnershipFilter] = useState('all')
  const [historyFilter, setHistoryFilter] = useState('all')
  const [showModal, setShowModal] = useState(false)
  const [showImport, setShowImport] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [domains, setDomains] = useState(mockDomains)
  const [apiError, setApiError] = useState('')

  useEffect(() => {
    api.listDomains().then((items: APIDomain[]) => {
      if (items.length > 0) setDomains(items.map(item => ({ ...item, registered: Boolean(item.registered), history: item.history_status, trademark: Boolean(item.trademark_risk), market: item.expected_market, brand: 0, original_use: '', notes: item.notes })))
    }).catch((error: Error) => setApiError(error.message))
  }, [])

  const filtered = domains.filter(d => {
    const matchesSearch = d.domain.toLowerCase().includes(search.toLowerCase())
    const matchesOwnership = ownershipFilter === 'all' || d.ownership === ownershipFilter
    const matchesHistory = historyFilter === 'all' || d.history === historyFilter
    return matchesSearch && matchesOwnership && matchesHistory
  })

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Domain Assets</h1>
          <p className="text-text-secondary text-sm">域名资产库、语义分析、自动匹配</p>
          {apiError && <p className="text-xs text-warning-600 mt-1">API 暂不可用，当前显示本地演示数据：{apiError}</p>}
        </div>
        <div className="flex gap-2">
          <Button variant="secondary" onClick={() => { setShowImport(true); }}>
            <Upload size={16} /> 批量导入 CSV
          </Button>
          <Button onClick={() => { setEditing(null); setShowModal(true); }}>
            <Plus size={16} /> 添加域名
          </Button>
        </div>
      </div>

      <Card>
        <CardHeader className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 p-4">
          <div className="flex flex-col sm:flex-row gap-3 w-full sm:w-auto">
            <div className="relative flex-1 max-w-md">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-text-tertiary" size={16} />
              <Input placeholder="搜索域名..." value={search} onChange={e => setSearch(e.target.value)} className="pl-9" />
            </div>
            <Select value={ownershipFilter} onChange={e => setOwnershipFilter(e.target.value)} options={[
              {value:'all',label:'全部持有'},{value:'owned',label:'自有'},{value:'registrar',label:'注册商'},{value:'none',label:'未持有'}]} className="w-36" />
            <Select value={historyFilter} onChange={e => setHistoryFilter(e.target.value)} options={[
              {value:'all',label:'全部历史'},{value:'clean',label:'干净'},{value:'unchecked',label:'未检查'},{value:'spam_risk',label:'垃圾风险'},{value:'penalty',label:'被处罚'}]} className="w-36" />
            <Button variant="secondary"><Download size={16} /> 导出</Button>
          </div>
        </CardHeader>
        <CardBody className="p-0">
          <div className="table-container">
            <table className="table">
              <thead>
                <tr>
                  <th>域名</th>
                  <th className="w-24">TLD</th>
                  <th className="w-24">注册</th>
                  <th className="w-24">持有</th>
                  <th className="w-28">历史</th>
                  <th className="w-20">商标</th>
                  <th className="w-24">目标市场</th>
                  <th className="w-20">品牌分</th>
                  <th className="w-20">AI分析</th>
                  <th className="w-40">原始用途 / 备注</th>
                  <th className="w-48">操作</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map(d => (
                  <tr key={d.id}>
                    <td className="font-mono font-medium">{d.domain}</td>
                    <td><Badge variant="neutral" className="text-xs">{d.tld}</Badge></td>
                    <td>{d.registered ? <CheckCircle size={14} className="text-green-600" /> : <span className="text-danger-500">否</span>}</td>
                    <td><Badge variant={d.ownership==='owned'?'success':d.ownership==='registrar'?'info':'neutral'} className="text-xs">{ownershipLabels[d.ownership as keyof typeof ownershipLabels]}</Badge></td>
                    <td><Badge variant={d.history==='clean'?'success':d.history==='unchecked'?'neutral':'danger'} className="text-xs">{historyLabels[d.history as keyof typeof historyLabels]}</Badge></td>
                    <td>{d.trademark ? <AlertTriangle size={14} className="text-danger-500" /> : <Shield size={14} className="text-green-600" />}</td>
                    <td>{d.market}</td>
                    <td className="font-mono">{d.brand || '-'}</td>
                    <td><Button variant="ghost" size="sm"><FileText size={14} /> 查看</Button></td>
                    <td className="text-text-secondary truncate max-w-[160px]">{d.original_use || d.notes}</td>
                    <td>
                      <div className="flex items-center gap-1">
                        <button className="p-1.5 rounded hover:bg-surface-tertiary text-text-secondary" title="查看"><Eye size={14} /></button>
                        <button className="p-1.5 rounded hover:bg-surface-tertiary text-text-secondary" title="编辑" onClick={() => { setEditing(d); setShowModal(true); }}><Edit size={14} /></button>
                        <button className="p-1.5 rounded hover:bg-surface-tertiary text-danger-500" title="删除"><Trash2 size={14} /></button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CardBody>
      </Card>

      <DomainModal show={showModal} onClose={() => setShowModal(false)} domain={editing} />
      <ImportModal show={showImport} onClose={() => setShowImport(false)} />
    </div>
  )
}

function DomainModal({ show, onClose, domain }: any) {
  const [form, setForm] = useState({
    domain: '', registered: false, ownership: 'none', tld: '',
    original_use: '', history: 'unchecked', trademark: false,
    market: 'Global', brand: '', notes: ''
  })

  if (!show) return null

  return (
    <Modal open={show} onClose={onClose} title={domain ? '编辑域名' : '添加域名'} size="md">
      <div className="grid gap-4 md:grid-cols-2">
        <div>
          <label className="label">域名 *</label>
          <Input value={form.domain} onChange={e => setForm({...form, domain: e.target.value})} placeholder="example.com" disabled={!!domain} />
        </div>
        <div>
          <label className="label">TLD</label>
          <Input value={form.tld} onChange={e => setForm({...form, tld: e.target.value})} placeholder=".com" />
        </div>
        <div className="flex items-end gap-2">
          <label className="flex items-center gap-2 cursor-pointer">
            <input type="checkbox" checked={form.registered} onChange={e => setForm({...form, registered: e.target.checked})} className="rounded border-border-default" />
            已注册
          </label>
        </div>
        <div>
          <label className="label">持有状态</label>
          <Select value={form.ownership} onChange={e => setForm({...form, ownership: e.target.value})} options={[
            {value:'owned',label:'自有'},{value:'registrar',label:'注册商'},{value:'none',label:'未持有'}]} />
        </div>
        <div>
          <label className="label">历史状态</label>
          <Select value={form.history} onChange={e => setForm({...form, history: e.target.value})} options={[
            {value:'unchecked',label:'未检查'},{value:'clean',label:'干净'},{value:'spam_risk',label:'垃圾风险'},{value:'penalty',label:'被处罚'}]} />
        </div>
        <div className="flex items-end gap-2">
          <label className="flex items-center gap-2 cursor-pointer">
            <input type="checkbox" checked={form.trademark} onChange={e => setForm({...form, trademark: e.target.checked})} className="rounded border-border-default" />
            商标风险
          </label>
        </div>
        <div>
          <label className="label">目标市场</label>
          <Select value={form.market} onChange={e => setForm({...form, market: e.target.value})} options={[
            {value:'Global',label:'全球'},{value:'US',label:'美国'},{value:'DE',label:'德国'},{value:'UK',label:'英国'}]} />
        </div>
        <div>
          <label className="label">品牌分 (0-100)</label>
          <Input type="number" min={0} max={100} value={form.brand} onChange={e => setForm({...form, brand: e.target.value})} placeholder="88" />
        </div>
        <div className="md:col-span-2">
          <label className="label">原始用途</label>
          <Input value={form.original_use} onChange={e => setForm({...form, original_use: e.target.value})} placeholder="未使用 / 购物导航 / 工具站" />
        </div>
        <div className="md:col-span-2">
          <label className="label">备注</label>
          <Input value={form.notes} onChange={e => setForm({...form, notes: e.target.value})} placeholder="语义分析备注..." />
        </div>
      </div>
      <div className="flex justify-end gap-3 mt-6 pt-4 border-t border-border-default">
        <Button variant="secondary" onClick={onClose}>取消</Button>
        <Button onClick={() => { console.log('save domain', form); onClose(); }}>保存</Button>
      </div>
    </Modal>
  )
}

function ImportModal({ show, onClose }: any) {
  const [csv, setCsv] = useState('')
  if (!show) return null
  return (
    <Modal open={show} onClose={onClose} title="批量导入域名 (CSV)" size="lg">
      <div className="space-y-4">
        <p className="text-sm text-text-secondary">每行一个域名，或 CSV 格式：domain,registered,ownership,tld,original_use,history,trademark,market,notes</p>
        <textarea
          className="w-full h-64 font-mono text-sm p-3 border border-border-default rounded-lg focus:outline-none focus:ring-2 focus:ring-brand-500"
          value={csv}
          onChange={e => setCsv(e.target.value)}
          placeholder="everclaw.com,true,owned,.com,未使用,clean,false,Global,宠物品牌
dynmeow.com,true,owned,.com,未使用,unchecked,false,Global,猫科技
..."
        />
        <div className="flex justify-end gap-3">
          <Button variant="secondary" onClick={onClose}>取消</Button>
          <Button onClick={() => { console.log('import', csv); onClose(); }}>导入</Button>
        </div>
      </div>
    </Modal>
  )
}