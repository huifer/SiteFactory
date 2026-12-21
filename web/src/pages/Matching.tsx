import { useEffect, useState } from 'react'
import { Search, Download, ArrowUpDown, ChevronLeft, ChevronRight, RefreshCw } from 'lucide-react'
import { api, type MatchRow } from '../lib/api'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Button } from '../components/ui/Button'


const scoreClass = (s: number) => s >= 80 ? 'text-brand-600' : s >= 60 ? 'text-warning-600' : 'text-danger-500'

export default function Matching() {
  const [matches, setMatches] = useState<MatchRow[]>([])
  const [apiError, setApiError] = useState('')
  const [search, setSearch] = useState('')
  const [productFilter, setProductFilter] = useState('all')
  const [domainFilter, setDomainFilter] = useState('all')
  const [sortBy, setSortBy] = useState('matchScore')
  const [sortDir, setSortDir] = useState('desc')

  const loadMatches = () => {
    api.matchMatrix().then(res => { setMatches(res.matches); setApiError('') }).catch((error: Error) => setApiError(error.message))
  }
  useEffect(loadMatches, [])

  const products = [...new Set(matches.map(m => m.product_name))]
  const domains = [...new Set(matches.map(m => m.domain))]

  let filtered = matches.filter(m => {
    const matchesSearch = m.product_name.toLowerCase().includes(search.toLowerCase()) ||
      m.domain.toLowerCase().includes(search.toLowerCase())
    const matchesProduct = productFilter === 'all' || m.product_name === productFilter
    const matchesDomain = domainFilter === 'all' || m.domain === domainFilter
    return matchesSearch && matchesProduct && matchesDomain
  })

  filtered.sort((a, b) => {
    const key = sortBy === 'matchScore' ? 'match_score' : sortBy === 'domainScore' ? 'domain_score' : sortBy
    const av = a[key as keyof typeof a] as number
    const bv = b[key as keyof typeof b] as number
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
          <p className="text-text-secondary text-sm">产品 × 域名组合矩阵 · 确定性域名评分（判断指标缺失时如实低分，不编造）</p>
          {apiError && <p className="text-xs text-warning-600 mt-1">API 暂不可用：{apiError}</p>}
        </div>
        <div className="flex gap-2">
          <Button variant="secondary"><Download size={16} /> 导出矩阵</Button>
          <Button onClick={loadMatches}><RefreshCw size={16} /> 重新计算</Button>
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
                    <td className="font-medium">{m.product_name}</td>
                    <td className="font-mono">{m.domain}</td>
                    <td className="font-mono font-semibold" style={{color: scoreClass(m.domain_score)}}>{m.domain_score}</td>
                    <td className="font-mono font-semibold" style={{color: scoreClass(m.match_score)}}>{m.match_score}</td>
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
                    <p className="font-medium">{m.product_name}</p>
                    <p className="text-sm text-text-secondary font-mono">{m.domain}</p>
                  </div>
                  <span className={`font-bold text-xl ${scoreClass(m.match_score)}`}>{m.match_score}</span>
                </div>
                <p className="text-sm text-text-secondary">{m.explanation}</p>
                <div className="flex gap-2 mt-3 pt-3 border-t border-border-default">
                  <Badge variant="info" className="text-xs">域名分 {m.domain_score}</Badge>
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