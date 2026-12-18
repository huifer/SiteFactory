import { useState } from 'react'
import { Save, RefreshCw, FileText, Database, Key, Server, Github, Cloud, Bot } from 'lucide-react'
import { Card, CardHeader, CardBody } from '../components/ui/Card'
import { Input } from '../components/ui/Input'
import { Select } from '../components/ui/Select'
import { Button } from '../components/ui/Button'
import { Badge } from '../components/ui/Badge'

const rulesFiles = [
  { file: 'product.yaml', desc: '产品评分权重、指标、分级阈值', version: 1 },
  { file: 'domain.yaml', desc: '域名评分权重、指标、分级阈值', version: 1 },
  { file: 'site.yaml', desc: '站点评分权重、指标、分级阈值', version: 1 },
  { file: 'hard-gates.yaml', desc: '硬性门槛（BLOCK/WARN）', version: 1 },
  { file: 'matching.yaml', desc: '匹配算法权重、综合分权重', version: 1 },
  { file: 'thresholds.yaml', desc: '全局阈值、生命周期复核节点', version: 1 },
]

export default function SettingsPage() {
  const [activeTab, setActiveTab] = useState<'rules'|'ai'|'db'|'export'>('rules')

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Rules & Settings</h1>
          <p className="text-text-secondary text-sm">权重配置、硬门槛、AI 模型、数据库、导出设置</p>
        </div>
        <div className="flex gap-2">
          <Button variant="secondary"><RefreshCw size={16} /> 重新加载规则</Button>
          <Button><Save size={16} /> 保存所有</Button>
        </div>
      </div>

      <div className="flex gap-2 border-b border-border-default mb-6">
        {[
          { id: 'rules', label: '评分规则', icon: FileText },
          { id: 'ai', label: 'AI & Agent', icon: Bot },
          { id: 'db', label: '数据库', icon: Database },
          { id: 'export', label: '导出设置', icon: Cloud },
        ].map(t => (
          <button
            key={t.id}
            onClick={() => setActiveTab(t.id as any)}
            className={`flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-t-lg border-b-2 transition-colors ${
              activeTab === t.id ? 'border-brand-500 text-brand-600' : 'border-transparent text-text-tertiary hover:text-text-primary'
            }`}
          >
            <t.icon size={16} /> {t.label}
          </button>
        ))}
      </div>

      {activeTab === 'rules' && (
        <div className="space-y-6">
          <Card>
            <CardHeader>
              <h3 className="font-semibold">YAML 规则文件 (./backend/rules/)</h3>
            </CardHeader>
            <CardBody>
              <div className="table-container">
                <table className="table">
                  <thead>
                    <tr>
                      <th className="w-48">文件</th>
                      <th>说明</th>
                      <th className="w-20">版本</th>
                      <th className="w-48">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rulesFiles.map(r => (
                      <tr key={r.file}>
                        <td className="font-mono font-medium">{r.file}</td>
                        <td className="text-text-secondary">{r.desc}</td>
                        <td><Badge variant="neutral" className="text-xs">v{r.version}</Badge></td>
                        <td>
                          <div className="flex gap-1">
                            <Button variant="ghost" size="sm">编辑</Button>
                            <Button variant="ghost" size="sm">查看</Button>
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
              <h3 className="font-semibold">规则版本管理</h3>
            </CardHeader>
            <CardBody className="space-y-4">
              <div className="grid gap-4 md:grid-cols-3">
                <div className="p-4 border border-border-default rounded-lg">
                  <p className="font-medium">当前版本</p>
                  <p className="text-2xl font-bold font-mono text-brand-600 mt-1">rules-v1-a1b2c3d4</p>
                  <p className="text-xs text-text-tertiary mt-2">加载时间: 2026-01-15 10:30:00</p>
                </div>
                <div className="p-4 border border-border-default rounded-lg">
                  <p className="font-medium">校验和</p>
                  <p className="font-mono text-sm text-text-secondary mt-1 break-all">a1b2c3d4e5f6...</p>
                </div>
                <div className="p-4 border border-border-default rounded-lg">
                  <p className="font-medium">最后修改</p>
                  <p className="text-sm text-text-secondary mt-1">product.yaml (2026-01-14)</p>
                </div>
              </div>
            </CardBody>
          </Card>
        </div>
      )}

      {activeTab === 'ai' && (
        <Card>
          <CardHeader>
            <h3 className="font-semibold">Pi Agent 配置</h3>
          </CardHeader>
          <CardBody className="space-y-6">
            <div className="grid gap-6 md:grid-cols-2">
              <div>
                <h4 className="font-medium mb-4 flex items-center gap-2"><Server size={18} /> Pi RPC</h4>
                <div className="space-y-4">
                  <div>
                    <label className="label">Pi 二进制路径</label>
                    <Input value="SITEFACTORY_PI_BINARY (from environment)" disabled />
                  </div>
                  <div>
                    <label className="label">启动参数</label>
                    <Input value="--mode rpc --no-session" />
                  </div>
                  <div>
                    <label className="label">会话目录</label>
                    <Input value="./data/sessions" />
                  </div>
                  <div>
                    <label className="label">默认超时 (秒)</label>
                    <Input type="number" value="120" />
                  </div>
                </div>
              </div>

              <div>
                <h4 className="font-medium mb-4 flex items-center gap-2"><Key size={18} /> 模型配置</h4>
                <div className="space-y-4">
                  <div>
                    <label className="label">Provider</label>
                    <Select value="magpie" options={[
                      {value:'magpie',label:'Magpie (Routing Group)'},
                      {value:'anthropic',label:'Anthropic'},
                      {value:'openai',label:'OpenAI'},
                      {value:'minimax',label:'MiniMax'},
                    ]} />
                  </div>
                  <div>
                    <label className="label">Model ID</label>
                    <Input value="group/haochi" />
                  </div>
                  <div>
                    <label className="label">Base URL</label>
                    <Input value="Configured by Pi/provider environment" />
                  </div>
                  <div>
                    <label className="label">Thinking Level</label>
                    <Select value="medium" options={[
                      {value:'low',label:'Low'},{value:'medium',label:'Medium'},{value:'high',label:'High'}
                    ]} />
                  </div>
                </div>
              </div>

              <div>
                <h4 className="font-medium mb-4 flex items-center gap-2"><Github size={18} /> Pi RPC 集成</h4>
                <div className="space-y-4">
                  <div>
                    <label className="label">Pi 路径</label>
                    <Input value="codex" />
                  </div>
                  <div>
                    <label className="label">工作目录模式</label>
                    <Select value="worktree" options={[
                      {value:'worktree',label:'Git Worktree (隔离)'},
                      {value:'subdir',label:'子目录'},
                    ]} />
                  </div>
                  <div>
                    <label className="label">单任务超时 (分钟)</label>
                    <Input type="number" value="15" />
                  </div>
                  <div>
                    <label className="label">默认参数</label>
                    <Input value="--skip-git-checks" />
                  </div>
                </div>
              </div>

              <div>
                <h4 className="font-medium mb-4 flex items-center gap-2"><Bot size={18} /> 已加载技能</h4>
                <div className="space-y-2">
                  {['sf-research','sf-decision','sf-plan','sf-build'].map(s => (
                    <Badge key={s} variant="success" className="w-full justify-start gap-2">{s}</Badge>
                  ))}
                </div>
              </div>
            </div>
          </CardBody>
        </Card>
      )}

      {activeTab === 'db' && (
        <Card>
          <CardHeader>
            <h3 className="font-semibold">数据库设置</h3>
          </CardHeader>
          <CardBody className="space-y-4">
            <div className="grid gap-4 md:grid-cols-2">
              <div>
                <label className="label">SQLite 路径</label>
                <Input value="./data/sitefactory.db" disabled />
              </div>
              <div>
                <label className="label">WAL 模式</label>
                <Select value="enabled" options={[{value:'enabled',label:'启用'},{value:'disabled',label:'禁用'}]} />
              </div>
              <div>
                <label className="label">Foreign Keys</label>
                <Select value="enabled" options={[{value:'enabled',label:'启用'},{value:'disabled',label:'禁用'}]} />
              </div>
              <div>
                <label className="label">Busy Timeout (ms)</label>
                <Input type="number" value="5000" />
              </div>
            </div>
            <div className="pt-4 border-t border-border-default">
              <h4 className="font-medium mb-3">迁移状态</h4>
              <div className="space-y-2 text-sm">
                <div className="flex items-center justify-between p-2 bg-surface-secondary rounded">
                  <span>初始 Schema (v1)</span>
                  <Badge variant="success">已应用</Badge>
                </div>
                <div className="flex items-center justify-between p-2 bg-surface-secondary rounded">
                  <span>规则版本表 (v2)</span>
                  <Badge variant="success">已应用</Badge>
                </div>
              </div>
            </div>
          </CardBody>
        </Card>
      )}

      {activeTab === 'export' && (
        <Card>
          <CardHeader>
            <h3 className="font-semibold">导出与报告设置</h3>
          </CardHeader>
          <CardBody className="space-y-6">
            <div>
              <h4 className="font-medium mb-4">默认导出格式</h4>
              <div className="flex gap-4 flex-wrap">
                {['Markdown (.md)', 'JSON (.json)', 'CSV (.csv)', 'HTML (.html)'].map(f => (
                  <label key={f} className="flex items-center gap-2 cursor-pointer">
                    <input type="checkbox" defaultChecked className="rounded border-border-default" />
                    <span className="text-sm">{f}</span>
                  </label>
                ))}
              </div>
            </div>
            <div>
              <h4 className="font-medium mb-4">导出目录</h4>
              <Input value="./exports" />
            </div>
            <div>
              <h4 className="font-medium mb-4">报告模板</h4>
              <Select value="default" options={[
                {value:'default',label:'默认模板'},
                {value:'executive',label:'高管摘要版'},
                {value:'technical',label:'技术详细版'},
              ]} />
            </div>
            <div>
              <h4 className="font-medium mb-4">自动导出触发</h4>
              <div className="space-y-2">
                <label className="flex items-center gap-2 cursor-pointer">
                  <input type="checkbox" defaultChecked className="rounded border-border-default" />
                  <span className="text-sm">评审完成自动导出</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input type="checkbox" className="rounded border-border-default" />
                  <span className="text-sm">定期导出 (每日)</span>
                </label>
              </div>
            </div>
          </CardBody>
        </Card>
      )}

      <div className="pt-4 border-t border-border-default flex justify-end gap-3">
        <Button variant="secondary">重置为默认</Button>
        <Button onClick={() => alert('配置已保存（演示模式）')}>保存配置</Button>
      </div>
    </div>
  )
}