import { useState, useEffect, useRef } from 'react'
import { Send, Bot, Terminal, FileText, Sparkles, Loader2, Zap, Copy } from 'lucide-react'
import { api, type AgentTask } from '../lib/api'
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

interface Task {
  id: number
  kind: string
  agent: string
  title: string
  status: string
  skill: string
  created_at: string
}

const mockTasks: Task[] = [
  { id: 1, kind: 'research', agent: 'pi', title: '产品发现: Automatic Cat Litter Box', status: 'done', skill: 'sf-research', created_at: '2026-01-10T10:00:00Z' },
  { id: 2, kind: 'research', agent: 'pi', title: '市场分析: US Pet Market', status: 'done', skill: 'sf-research', created_at: '2026-01-10T11:30:00Z' },
  { id: 3, kind: 'plan', agent: 'pi', title: '生成网站规划包: everclaw.com', status: 'running', skill: 'sf-plan', created_at: '2026-01-12T09:00:00Z' },
  { id: 4, kind: 'build', agent: 'codex', title: 'Astro 初始化 + Tailwind 配置', status: 'pending', skill: 'sf-build', created_at: '2026-01-12T10:00:00Z' },
  { id: 5, kind: 'build', agent: 'codex', title: '路由 + 组件库搭建', status: 'pending', skill: 'sf-build', created_at: '2026-01-12T10:00:00Z' },
]

const skills = [
  { id: 'sf-research', name: 'sf-research', desc: '产品发现、市场分析、竞品调研、关键词挖掘、域名语义分析' },
  { id: 'sf-decision', name: 'sf-decision', desc: '确定性评分、硬性门槛、匹配矩阵、最终裁决' },
  { id: 'sf-plan', name: 'sf-plan', desc: '网站规划包生成：路由、关键词地图、内容计划、技术规格' },
  { id: 'sf-build', name: 'sf-build', desc: 'Pi 任务分派、执行跟踪、验收' },
]

export default function AIWorkspace() {
  const [messages, setMessages] = useState<Message[]>([
    { id: '1', role: 'system', content: 'SiteFactory AI Workspace 已就绪。Pi RPC 子进程运行中，已加载 sf-research, sf-decision, sf-plan, sf-build 技能。', timestamp: new Date().toISOString() },
    { id: '2', role: 'assistant', content: '你好！我是你的 SiteFactory 决策助手。我可以帮你：\n\n1. **研究产品** - `/skill:sf-research product_discovery` 发现新机会\n2. **评分决策** - `/skill:sf-decision score_product` 确定性评分\n3. **生成规划** - `/skill:sf-plan` 生成网站完整规划包\n4. **分派构建** - `/skill:sf-build` 生成 Pi 任务文件\n\n请输入指令或直接提问。', timestamp: new Date().toISOString() },
  ])
  const [input, setInput] = useState('')
  const [streaming, setStreaming] = useState(false)
  const [selectedSkill, setSelectedSkill] = useState('sf-research')
  const [showSkillModal, setShowSkillModal] = useState(false)
  const [tasks, setTasks] = useState(mockTasks)

  useEffect(() => {
    api.listTasks().then((items: AgentTask[]) => { if (items.length > 0) setTasks(items) }).catch(() => undefined)
  }, [])
  const messagesEndRef = useRef<HTMLDivElement>(null)

  const scrollToBottom = () => messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  useEffect(() => { scrollToBottom() }, [messages])

  const handleSend = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!input.trim() || streaming) return

    const userMsg: Message = { id: Date.now().toString(), role: 'user', content: input, timestamp: new Date().toISOString() }
    setMessages(prev => [...prev, userMsg])
    const cmd = input
    setInput('')
    setStreaming(true)

    // 模拟 Pi RPC 调用
    setTimeout(() => {
      let response = ''
      if (cmd.startsWith('/skill:')) {
        const skill = cmd.split(' ')[0].replace('/skill:', '')
        response = `✅ 已调用技能 **${skill}**\n\n模拟执行中...\n\n\`\`\`json\n{\n  "task_id": ${Date.now()},\n  "skill": "${skill}",\n  "status": "running",\n  "prompt": "${cmd}"\n}\n\`\`\``
      } else if (cmd.includes('score')) {
        response = `📊 **评分结果** (模拟)\n\n| 维度 | 得分 |\n|---|---:|\n| Product Score | **88.4** |\n| Domain Score  | **94.0** |\n| Site Score    | **94.5** |\n| **Final**     | **91.2** |\n\n**结论**: GO (强烈推荐)\n\n\`\`\`json\n{"decision":"GO","gates":[{"id":"has_product","status":"PASS"}]}\n\`\`\``
      } else if (cmd.includes('match')) {
        response = `🔍 **匹配矩阵 Top 5**\n\n| 产品 | 域名 | 匹配分 |\n|---|---|---:|\n| Auto Cat Litter Box | everclaw.com | **94** |\n| Auto Cat Litter Box | dynmeow.com | **91** |\n| Smart Cat Feeder | everclaw.com | **92** |\n| Smart Cat Feeder | dynmeow.com | **89** |\n| AI News Aggregator | realtimeworld.ai | **95** |`
      } else {
        response = `🤖 **AI 回复**\n\n收到指令：${cmd}\n\n可用命令：\n- \`/skill:sf-research product_discovery --market US --model Affiliate\`\n- \`/skill:sf-decision score_product --json {...}\`\n- \`/skill:sf-decision match --project 1\`\n- \`/skill:sf-plan --project 1 --product 5 --domain 3\`\n- \`/skill:sf-build --project 1 --plan ./website-plan\``
      }

      const assistantMsg: Message = { id: (Date.now()+1).toString(), role: 'assistant', content: response, timestamp: new Date().toISOString() }
      setMessages(prev => [...prev, assistantMsg])
      setStreaming(false)
    }, 800)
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
                      <th className="w-20">类型</th>
                      <th>标题</th>
                      <th className="w-24">Agent</th>
                      <th className="w-28">状态</th>
                      <th className="w-24">技能</th>
                    </tr>
                  </thead>
                  <tbody>
                    {tasks.map(t => (
                      <tr key={t.id}>
                        <td><Badge variant="info" className="text-xs">{t.kind}</Badge></td>
                        <td className="text-text-secondary truncate max-w-[200px]">{t.title}</td>
                        <td><Badge variant={t.agent==='pi'?'info':'neutral'} className="text-xs">{t.agent}</Badge></td>
                        <td><Badge variant={t.status==='done'?'success':t.status==='running'?'warning':'neutral'} className="text-xs">{t.status}</Badge></td>
                        <td className="font-mono text-xs text-text-tertiary">{t.skill}</td>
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
              <Button variant="secondary" className="w-full justify-start" onClick={() => {
                setInput('/skill:sf-research product_discovery --market US --model Affiliate --category "Pet Supplies" --budget Solo')
                handleSend({preventDefault:()=>{}} as any)
              }}>
                <Sparkles size={16} /> AI 选品发现
              </Button>
              <Button variant="secondary" className="w-full justify-start" onClick={() => {
                setInput('/skill:sf-decision score_product --json {"search_volume":50000}')
                handleSend({preventDefault:()=>{}} as any)
              }}>
                <BarChart2 size={16} /> 确定性评分
              </Button>
              <Button variant="secondary" className="w-full justify-start" onClick={() => {
                setInput('/skill:sf-decision match --project 1')
                handleSend({preventDefault:()=>{}} as any)
              }}>
                <GitCompare size={16} /> 匹配矩阵
              </Button>
              <Button variant="secondary" className="w-full justify-start" onClick={() => {
                setInput('/skill:sf-plan --project 1 --product 5 --domain 3')
                handleSend({preventDefault:()=>{}} as any)
              }}>
                <FileText size={16} /> 生成规划包
              </Button>
              <Button variant="secondary" className="w-full justify-start" onClick={() => {
                setInput('/skill:sf-build --project 1 --plan ./website-plan')
                handleSend({preventDefault:()=>{}} as any)
              }}>
                <Terminal size={16} /> 分派构建任务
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