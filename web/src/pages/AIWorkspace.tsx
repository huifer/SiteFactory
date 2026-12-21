import { useState, useEffect, useRef } from 'react'
import { Send, Bot, Terminal, FileText, Sparkles, Loader2, Zap, Copy } from 'lucide-react'
import { api, type AgentTask, type Project, type Product, type Domain } from '../lib/api'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Button } from '../components/ui/Button'
import { SkillDetailModal } from '../components/SkillDetailModal'

interface Message {
  id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  timestamp: string
  streaming?: boolean
}

const skills = [
  { id: 'sf-sitefactory', name: 'sf-sitefactory', desc: '端到端产品到建站、发布和生命周期复盘' },
  { id: 'sf-research', name: 'sf-research', desc: '产品发现、市场分析、竞品调研、关键词与域名证据' },
  { id: 'sf-decision', name: 'sf-decision', desc: '确定性评分、硬性门槛、最终裁决' },
  { id: 'sf-plan', name: 'sf-plan', desc: '网站规划包、技术栈决策与可执行任务 DAG' },
  { id: 'sf-stack-selector', name: 'sf-stack-selector', desc: 'Astro / TanStack Start 场景化选择' },
  { id: 'sf-visual-direction', name: 'sf-visual-direction', desc: '视觉方向、设计令牌、响应式与动效规范' },
  { id: 'sf-content-model', name: 'sf-content-model', desc: '类型化内容模型、路由映射与证据边界' },
  { id: 'sf-implementation', name: 'sf-implementation', desc: 'Astro / TanStack Start 生产实现' },
  { id: 'sf-seo-structured-data', name: 'sf-seo-structured-data', desc: 'Metadata、JSON-LD、Sitemap、Robots' },
  { id: 'sf-performance-assets', name: 'sf-performance-assets', desc: '图片、字体、JS/CSS 与 Core Web Vitals' },
  { id: 'sf-quality-gate', name: 'sf-quality-gate', desc: '发布前质量门与证据报告' },
  { id: 'sf-release', name: 'sf-release', desc: '预览、发布、回滚与上线检查' },
  { id: 'sf-task-orchestrator', name: 'sf-task-orchestrator', desc: '任务 DAG、依赖、重试与状态管理' },
]

export default function AIWorkspace() {
  const [projects, setProjects] = useState<Project[]>([])
  const [products, setProducts] = useState<Product[]>([])
  const [domains, setDomains] = useState<Domain[]>([])
  const [pipelineProject, setPipelineProject] = useState('')
  const [pipelineProduct, setPipelineProduct] = useState('')
  const [pipelineDomain, setPipelineDomain] = useState('')
  const [pipelineBusy, setPipelineBusy] = useState(false)
  const [pipelineResult, setPipelineResult] = useState('')
  const [messages, setMessages] = useState<Message[]>([
    { id: '1', role: 'system', content: 'SiteFactory AI Workspace 已就绪。Pi RPC 子进程运行中，已加载端到端建站、研究、决策、规划、视觉、内容、实现、SEO、性能、QA、发布与任务编排技能。', timestamp: new Date().toISOString() },
    { id: '2', role: 'assistant', content: '你好！我是你的 SiteFactory 建站助手。我可以帮你：\n\n1. **研究并选品** - 采集带来源和验证状态的产品/市场证据\n2. **确定性决策** - 运行 Product / Domain / Site Score 与硬门槛\n3. **技术栈与规划** - 自动选择 Astro 或 TanStack Start，生成路由/内容/视觉/SEO 合约\n4. **自动建站** - Pi 按 DAG 执行视觉、内容模型、页面、JSON-LD、性能与 QA\n5. **发布与复盘** - 准备预览/生产/回滚，并按 30/60/90/180 天复盘\n\n请输入产品目标，或直接执行下一步。', timestamp: new Date().toISOString() },
  ])
  const [input, setInput] = useState('')
  const [streaming, setStreaming] = useState(false)
  const [selectedSkill, setSelectedSkill] = useState('sf-sitefactory')
  const [showSkillModal, setShowSkillModal] = useState(false)
  const [tasks, setTasks] = useState<AgentTask[]>([])

  useEffect(() => {
    const loadTasks = () => api.listTasks().then((items: AgentTask[]) => setTasks(items)).catch(() => undefined)
    loadTasks()
    api.listProjects().then(setProjects).catch(() => undefined)
    api.listProducts().then(setProducts).catch(() => undefined)
    api.listDomains().then(setDomains).catch(() => undefined)
    // Task statuses change while the Pi pipeline runs; poll while the page is open.
    const timer = window.setInterval(loadTasks, 10000)
    return () => window.clearInterval(timer)
  }, [])
  const runPipeline = async () => {
    if (!pipelineProject || !pipelineProduct || !pipelineDomain || pipelineBusy) return
    setPipelineBusy(true)
    setPipelineResult('')
    try {
      const res = await api.startPipeline(Number(pipelineProject), { product_id: Number(pipelineProduct), domain_id: Number(pipelineDomain) })
      setPipelineResult(`规划包: ${res.plan}\n任务目录: ${res.task_directory}\n综合分: ${res.final_score}\n任务数: ${res.tasks?.length ?? 0}\nPi 流水线已开始按依赖顺序执行。`)
      const items = await api.listTasks()
      if (items.length > 0) setTasks(items)
    } catch (error) {
      setPipelineResult(`启动失败: ${(error as Error).message}`)
    } finally {
      setPipelineBusy(false)
    }
  }

  const messagesEndRef = useRef<HTMLDivElement>(null)

  const sendCommand = (command: string) => {
    if (streaming || !command.trim()) return
    setInput('')
    void handleCommand(command)
  }

  const scrollToBottom = () => messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  useEffect(() => { scrollToBottom() }, [messages])

  const handleSend = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!input.trim() || streaming) return
    const cmd = input
    setInput('')
    setStreaming(true)
    await handleCommand(cmd)
  }

  const handleCommand = async (cmd: string) => {
    const userMsg: Message = { id: Date.now().toString(), role: 'user', content: cmd, timestamp: new Date().toISOString() }
    setMessages(prev => [...prev, userMsg])
    setStreaming(true)

    const reply = (content: string) => {
      const assistantMsg: Message = { id: (Date.now() + 1).toString(), role: 'assistant', content, timestamp: new Date().toISOString() }
      setMessages(prev => [...prev, assistantMsg])
      setStreaming(false)
    }

    // Real API calls only — this workspace never fabricates scores or task states.
    const scoreMatch = cmd.match(/score[_ ](product|domain|site)\s+--json\s+(\{.*\})/)
    if (scoreMatch) {
      try {
        const values = JSON.parse(scoreMatch[2])
        const result: any = await api.score(scoreMatch[1] as 'product' | 'domain' | 'site', values)
        const rows = (result.dimensions ?? []).map((d: any) => `| ${d.id} | ${d.score} | ${d.status} |`).join('\n')
        reply(`📊 **${scoreMatch[1]} Score**（确定性评分）\n\n总分: **${result.score}** · 结论: ${result.verdict || '—'} · 状态: ${result.status}\n\n| 维度 | 得分 | 状态 |\n|---|---:|---|\n${rows || '(无维度数据)'}\n\n缺失指标: ${(result.missing ?? []).join(', ') || '无'}`)
      } catch (error) {
        reply(`❌ 评分失败: ${(error as Error).message}`)
      }
      return
    }
    if (cmd.includes('match')) {
      reply('🔍 匹配矩阵请在 Matching 页面查看（真实数据来自产品×域名评分）。CLI 等价操作：`sitefactory eval --project ID --product ID --domain ID`。')
      return
    }
    const taskMatch = cmd.match(/run[_ ]task\s+(\d+)/)
    if (taskMatch) {
      try {
        const res = await api.runTask(Number(taskMatch[1]))
        reply(`▶️ 任务 ${res.task_id} 已提交给 Pi 执行（status: ${res.status}）。任务状态会在下方列表自动刷新。`)
        const items = await api.listTasks()
        setTasks(items)
      } catch (error) {
        reply(`❌ 启动任务失败: ${(error as Error).message}`)
      }
      return
    }
    if (cmd.startsWith('/skill:')) {
      const skill = cmd.split(' ')[0].replace('/skill:', '')
      reply(`ℹ️ 技能 **${skill}** 由后端 Pi 流水线在任务执行时加载（见任务列表的 skill 列）。本对话界面不直接执行技能；请使用上方「一键建站流水线」或 \`sitefactory pipeline\` CLI。`)
      return
    }
    reply('可用操作（全部走真实 API，不模拟数据）：\n- `score product --json {"search_volume":60000,...}` — 确定性产品评分\n- `score domain --json {...}` / `score site --json {...}`\n- `run task <id>` — 把任务提交给 Pi 执行\n- 一键建站流水线：上方表单（项目需 approved）\n- CLI：`sitefactory pipeline --project 1 --product 1 --domain 1 --out exports/1`')
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">AI Workspace</h1>
          <p className="text-text-secondary text-sm">Pi RPC + Skills · Pi 任务分派 · 执行记录</p>
        </div>
        <div className="flex items-center gap-3">
          <Select value={selectedSkill} onChange={e => setSelectedSkill(e.target.value)}
            options={skills.map(s => ({value: s.id, label: s.name}))} className="w-40" />
          <Button variant="secondary" onClick={() => setShowSkillModal(true)}><Sparkles size={16} /> 技能详情</Button>
        </div>
      </div>

      <div className="grid lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 flex flex-col">
          <Card className="flex-1 flex flex-col min-h-0">
            <CardHeader className="flex items-center justify-between">
              <h3 className="font-semibold">对话</h3>
              <div className="flex items-center gap-2">
                <span className={`w-2 h-2 rounded-full ${streaming ? 'bg-brand-500 animate-pulse' : 'bg-green-500'}`}></span>
                <span className="text-xs text-text-tertiary">{streaming ? '思考中...' : '就绪'}</span>
              </div>
            </CardHeader>
            <CardBody className="flex-1 overflow-y-auto p-4 space-y-4 min-h-[400px]">
              {messages.map(msg => (
                <div key={msg.id} className={`flex gap-3 ${msg.role === 'user' ? 'flex-row-reverse' : ''}`}>
                  <div className={`w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 ${
                    msg.role === 'user' ? 'bg-brand-100 text-brand-600' :
                    msg.role === 'assistant' ? 'bg-purple-100 text-purple-600' :
                    'bg-surface-tertiary text-text-tertiary'
                  }`}>
                    {msg.role === 'user' ? <UserIcon size={16} /> : msg.role === 'assistant' ? <Bot size={16} /> : <Terminal size={16} />}
                  </div>
                  <div className={`max-w-[70%] ${msg.role === 'user' ? 'text-right' : ''}`}>
                    <div className={`prose prose-sm dark:prose-invert ${msg.role === 'user' ? 'bg-brand-50' : 'bg-surface-secondary'} rounded-lg p-3`}>
                      {msg.content.split('\n').map((line, i) => (
                        <p key={i} className="whitespace-pre-wrap">{line}</p>
                      ))}
                    </div>
                    <div className="flex items-center justify-end gap-2 mt-1 text-xs text-text-tertiary">
                      <span>{new Date(msg.timestamp).toLocaleTimeString()}</span>
                      {msg.role === 'assistant' && (
                        <Button variant="ghost" size="sm" className="h-6 px-2 py-0"><Copy size={12} /></Button>
                      )}
                    </div>
                  </div>
                </div>
              ))}
              <div ref={messagesEndRef} />
            </CardBody>
            <CardHeader className="border-t border-border-default p-4">
              <form onSubmit={handleSend} className="flex gap-2">
                <Input
                  value={input}
                  onChange={e => setInput(e.target.value)}
                  placeholder={streaming ? '正在思考...' : '输入指令或问题，以 /skill: 开头调用技能...'}
                  disabled={streaming}
                  className="flex-1"
                />
                <Button type="submit" disabled={streaming || !input.trim()}>
                  {streaming ? <Loader2 size={16} className="animate-spin" /> : <Send size={16} />}
                </Button>
              </form>
              <p className="text-xs text-text-tertiary mt-2">
                快捷：<kbd className="px-1.5 py-0.5 bg-surface-tertiary rounded text-xs font-mono">Enter</kbd> 发送 ·
                <kbd className="px-1.5 py-0.5 bg-surface-tertiary rounded text-xs font-mono">Shift+Enter</kbd> 换行
              </p>
            </CardHeader>
          </Card>
        </div>

        <div className="space-y-6">
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <h3 className="font-semibold">一键建站流水线</h3>
                <Sparkles size={18} className="text-brand-500" />
              </div>
            </CardHeader>
            <CardBody className="space-y-3">
              <div>
                <label className="label">项目（需已 approved）</label>
                <Select value={pipelineProject} onChange={e => setPipelineProject(e.target.value)}
                  options={[{value:'',label:'选择项目'},...projects.map(p => ({value:String(p.id),label:`${p.name} (${p.status})`}))]} />
              </div>
              <div>
                <label className="label">产品</label>
                <Select value={pipelineProduct} onChange={e => setPipelineProduct(e.target.value)}
                  options={[{value:'',label:'选择产品'},...products.map(p => ({value:String(p.id),label:p.name}))]} />
              </div>
              <div>
                <label className="label">域名</label>
                <Select value={pipelineDomain} onChange={e => setPipelineDomain(e.target.value)}
                  options={[{value:'',label:'选择域名'},...domains.map(d => ({value:String(d.id),label:d.domain}))]} />
              </div>
              <Button className="w-full" disabled={pipelineBusy || !pipelineProject || !pipelineProduct || !pipelineDomain} onClick={runPipeline}>
                {pipelineBusy ? <Loader2 size={16} className="animate-spin" /> : <Sparkles size={16} />}
                {pipelineBusy ? '规划生成中...' : '生成规划并启动 Pi 流水线'}
              </Button>
              {pipelineResult && <pre className="text-xs bg-surface-tertiary rounded-lg p-3 whitespace-pre-wrap text-text-secondary">{pipelineResult}</pre>}
              <p className="text-xs text-text-tertiary">流程：技术栈决策 → 视觉 → 内容模型 → 实现 → JSON-LD/SEO → 性能 → 质量门 → 发布包。每步有依赖与验收，失败自动停线。</p>
            </CardBody>
          </Card>

          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <h3 className="font-semibold">技能面板</h3>
                <Zap size={18} className="text-warning-500" />
              </div>
            </CardHeader>
            <CardBody className="space-y-3">
              {skills.map(s => (
                <button
                  key={s.id}
                  onClick={() => setSelectedSkill(s.id)}
                  className={`w-full text-left p-3 rounded-lg border transition-colors ${
                    selectedSkill === s.id ? 'border-brand-300 bg-brand-50' : 'border-border-default hover:border-brand-300'
                  }`}
                >
                  <p className="font-medium text-sm">{s.name}</p>
                  <p className="text-xs text-text-tertiary mt-1">{s.desc}</p>
                </button>
              ))}
            </CardBody>
          </Card>

          <Card>
            <CardHeader>
              <h3 className="font-semibold">执行任务</h3>
            </CardHeader>
            <CardBody className="p-0">
              <div className="table-container">
                <table className="table">
                  <thead>
                    <tr>
                      <th className="w-24">阶段</th>
                      <th>标题</th>
                      <th className="w-20">Agent</th>
                      <th className="w-28">状态</th>
                      <th className="w-36">技能</th>
                      <th className="w-40">依赖</th>
                    </tr>
                  </thead>
                  <tbody>
                    {tasks.map(t => (
                      <tr key={t.id}>
                        <td><Badge variant="info" className="text-xs">{t.phase || t.kind}</Badge></td>
                        <td className="text-text-secondary truncate max-w-[200px]">{t.title}</td>
                        <td><Badge variant="info" className="text-xs">{t.agent}</Badge></td>
                        <td><Badge variant={t.status==='done'?'success':t.status==='running'?'warning':'neutral'} className="text-xs">{t.status}</Badge></td>
                        <td className="font-mono text-xs text-text-tertiary">{t.skill}</td>
                        <td className="font-mono text-xs text-text-tertiary truncate max-w-[160px]">{t.depends_on || '[]'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </CardBody>
          </Card>

          <Card>
            <CardHeader>
              <h3 className="font-semibold">快速操作</h3>
            </CardHeader>
            <CardBody className="space-y-2">
              <Button variant="secondary" className="w-full justify-start" onClick={() => sendCommand('/skill:sf-research product_discovery --market US --model Affiliate --category "Pet Supplies" --budget Solo')}>
                <Sparkles size={16} /> AI 选品发现
              </Button>
              <Button variant="secondary" className="w-full justify-start" onClick={() => sendCommand(`score product --json {"search_volume":50000}`)}>
                <BarChart2 size={16} /> 确定性评分
              </Button>
              <Button variant="secondary" className="w-full justify-start" onClick={() => sendCommand('match')}>
                <GitCompare size={16} /> 匹配矩阵
              </Button>
              <Button variant="secondary" className="w-full justify-start" onClick={() => sendCommand('sitefactory plan CLI: sitefactory plan --project 1 --product 1 --domain 1')}>
                <FileText size={16} /> 生成建站规划
              </Button>
              <Button variant="secondary" className="w-full justify-start" onClick={() => sendCommand('sitefactory tasks CLI: sitefactory tasks --project 1 --plan ./exports/project-1-plan')}>
                <Terminal size={16} /> 创建自动建站任务
              </Button>
            </CardBody>
          </Card>
        </div>
      </div>

      <SkillDetailModal show={showSkillModal} onClose={() => setShowSkillModal(false)} skills={skills} />
    </div>
  )
}

// Icons
function UserIcon({size}:{size:number}) { return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg> }
function BarChart2({size}:{size:number}) { return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><line x1="18" y1="20" x2="18" y2="10"/><line x1="12" y1="20" x2="12" y2="4"/><line x1="6" y1="20" x2="6" y2="14"/></svg> }
function GitCompare({size}:{size:number}) { return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><circle cx="18" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><path d="M13 6h3a2 2 0 0 1 2 2v7"/><path d="M11 18H8a2 2 0 0 1-2-2V9"/></svg> }