import { useState } from 'react'
import { Search, Download, ArrowUpDown, ChevronLeft, ChevronRight, RefreshCw } from 'lucide-react'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Button } from '../components/ui/Button'

const mockMatches = [
  { product: 'Automatic Cat Litter Box', productId: 1, domain: 'everclaw.com', domainId: 1, domainScore: 94, matchScore: 94, explanation: '域名具备宠物用品品牌延展空间，可覆盖猫砂盆、饮水机、智能喂食器等品类' },
  { product: 'Automatic Cat Litter Box', productId: 1, domain: 'dynmeow.com', domainId: 2, domainScore: 91, matchScore: 91, explanation: '猫科技感强，适合智能猫砂盆定位' },
  { product: 'Smart Cat Feeder', productId: 2, domain: 'everclaw.com', domainId: 1, domainScore: 92, matchScore: 92, explanation: '品牌延展性强，宠物智能设备品类自然契合' },
  { product: 'Smart Cat Feeder', productId: 2, domain: 'dynmeow.com', domainId: 2, domainScore: 89, matchScore: 89, explanation: '域名语义直接指向猫喂食场景' },
  { product: 'Budget Robot Vacuum', productId: 3, domain: 'runtoobuy.com', domainId: 3, domainScore: 65, matchScore: 65, explanation: '通用购物域名，缺乏品类专属性' },
  { product: 'Pomodoro SaaS', productId: 4, domain: 'focusednext.com', domainId: 5, domainScore: 82, matchScore: 82, explanation: '专注/效率语义高度契合 Pomodoro 产品' },
  { product: 'AI News Aggregator', productId: 5, domain: 'realtimeworld.ai', domainId: 6, domainScore: 95, matchScore: 95, explanation: '.ai TLD + realtime 语义完美匹配 AI 实时资讯' },
  { product: 'AI News Aggregator', productId: 5, domain: 'everclaw.com', domainId: 1, domainScore: 42, matchScore: 42, explanation: '宠物语义与 AI 资讯完全不匹配' },
]

const scoreClass = (s: number) => s >= 80 ? 'text-brand-600' : s >= 60 ? 'text-warning-600' : 'text-danger-500'

export default function Matching() {
  const [search, setSearch] = useState('')
  const [productFilter, setProductFilter] = useState('all')
  const [domainFilter, setDomainFilter] = useState('all')
  const [sortBy, setSortBy] = useState('matchScore')
  const [sortDir, setSortDir] = useState('desc')

  const products = [...new Set(mockMatches.map(m => m.product))]
  const domains = [...new Set(mockMatches.map(m => m.domain))]

  let filtered = mockMatches.filter(m => {
    const matchesSearch = m.product.toLowerCase().includes(search.toLowerCase()) ||
      m.domain.toLowerCase().includes(search.toLowerCase())
    const matchesProduct = productFilter === 'all' || m.product === productFilter
    const matchesDomain = domainFilter === 'all' || m.domain === domainFilter
    return matchesSearch && matchesProduct && matchesDomain
  })

  filtered.sort((a, b) => {
    const av = a[sortBy as keyof typeof a] as number
    const bv = b[sortBy as keyof typeof b] as number
    return sortDir === 'desc' ? bv - av : av - bv
  })

  const handleSort = (col: string) => {
    if (sortBy === col) setSortDir(d => d === 'desc' ? 'asc' : 'desc')
    else { setSortBy(col); setSortDir('desc') }
  }

  const SortIcon = ({ col }: { col: string }) => {
    if (sortBy !== col) return <ArrowUpDown size={14} className="text-text-tertiary ml-1" />
    return sortDir === 'desc' ? <ChevronLeft size={14} className="text-brand-600 ml-1" /> : <ChevronRight size={14} className="text-brand-600 ml-1" />
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Matching Engine</h1>
          <p className="text-text-secondary text-sm">产品 × 域名组合矩阵 · 语义匹配评分</p>
        </div>
        <div className="flex gap-2">
          <Button variant="secondary"><Download size={16} /> 导出矩阵</Button>
          <Button><RefreshCw size={16} /> 重新计算</Button>
        </div>
      </div>

      <Card>
        <CardHeader className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 p-4">
          <div className="flex flex-col sm:flex-row gap-3 w-full sm:w-auto">
            <div className="relative flex-1 max-w-md">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-text-tertiary" size={16} />
              <Input placeholder="搜索产品、域名..." value={search} onChange={e => setSearch(e.target.value)} className="pl-9" />
            </div>
            <Select value={productFilter} onChange={e => setProductFilter(e.target.value)} options={[
              {value:'all',label:'全部产品'}, ...products.map(p=>({value:p,label:p}))
            ]} className="w-52" />
            <Select value={domainFilter} onChange={e => setDomainFilter(e.target.value)} options={[
              {value:'all',label:'全部域名'}, ...domains.map(d=>({value:d,label:d}))
            ]} className="w-52" />
          </div>
        </CardHeader>
        <CardBody className="p-0">
          <div className="table-container">
            <table className="table">
              <thead>
                <tr>
                  <th onClick={() => handleSort('product')} className="cursor-pointer select-none flex items-center gap-1">
                    产品 <SortIcon col="product" />
                  </th>
                  <th onClick={() => handleSort('domain')} className="cursor-pointer select-none flex items-center gap-1">
                    域名 <SortIcon col="domain" />
                  </th>
                  <th onClick={() => handleSort('domainScore')} className="cursor-pointer select-none flex items-center gap-1 w-28">
                    域名分 <SortIcon col="domainScore" />
                  </th>
                  <th onClick={() => handleSort('matchScore')} className="cursor-pointer select-none flex items-center gap-1 w-28">
                    匹配分 <SortIcon col="matchScore" />
                  </th>
                  <th>匹配解释</th>
                  <th className="w-36">操作</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map((m, i) => (
                  <tr key={i}>
                    <td className="font-medium">{m.product}</td>
                    <td className="font-mono">{m.domain}</td>
                    <td className="font-mono font-semibold" style={{color: scoreClass(m.domainScore)}}>{m.domainScore}</td>
                    <td className="font-mono font-semibold" style={{color: scoreClass(m.matchScore)}}>{m.matchScore}</td>
                    <td className="text-text-secondary max-w-[300px] truncate">{m.explanation}</td>
                    <td>
                      <div className="flex items-center gap-1">
                        <Button variant="ghost" size="sm">选用</Button>
                        <Button variant="ghost" size="sm">详情</Button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CardBody>
      </Card>

      <Card>
        <CardHeader>
          <h2 className="text-lg font-semibold">推荐 Top 组合</h2>
        </CardHeader>
        <CardBody>
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {filtered.slice(0, 6).map((m, i) => (
              <div key={i} className="p-4 border border-border-default rounded-lg hover:border-brand-300 transition-colors">
                <div className="flex items-start justify-between mb-2">
                  <div>
                    <p className="font-medium">{m.product}</p>
                    <p className="text-sm text-text-secondary font-mono">{m.domain}</p>
                  </div>
                  <span className={`font-bold text-xl ${scoreClass(m.matchScore)}`}>{m.matchScore}</span>
                </div>
                <p className="text-sm text-text-secondary">{m.explanation}</p>
                <div className="flex gap-2 mt-3 pt-3 border-t border-border-default">
                  <Badge variant="info" className="text-xs">域名分 {m.domainScore}</Badge>
                  <Badge variant="neutral" className="text-xs">产品评分待查</Badge>
                </div>
              </div>
            ))}
          </div>
        </CardBody>
      </Card>
    </div>
  )
}

// Need to add RefreshCw import