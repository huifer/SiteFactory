import { useState } from 'react'
import { FileText, Code, Settings2, Copy } from 'lucide-react'
import { Modal } from '../components/ui/Modal'
import { Button } from '../components/ui/Button'

interface SkillDetailModalProps {
  show: boolean
  onClose: () => void
  skills: any[]
}

export function SkillDetailModal({ show, onClose, skills }: SkillDetailModalProps) {
  const [selected, setSelected] = useState(skills[0]?.id)

  if (!show) return null

  const skillDetails: Record<string, any> = {
    'sf-research': {
      name: 'sf-research',
      desc: '产品发现、市场分析、竞品调研、关键词挖掘、域名语义分析',
      commands: [
        { cmd: 'product_discovery', desc: 'AI 选品发现', args: '--market US --model Affiliate --category "Pet Supplies" --budget Solo' },
        { cmd: 'market_analysis', desc: '市场规模/趋势/季节性', args: '--product "Auto Cat Litter Box" --market US' },
        { cmd: 'competitor_research', desc: 'Top 10 竞品站点/流量/内容策略', args: '--keywords "cat litter box" --market US' },
        { cmd: 'keyword_research', desc: '关键词列表(volume/cpc/kd/intent)', args: '--seed "cat litter" --market US --lang en' },
        { cmd: 'domain_analysis', desc: '域名语义定位/品类/市场/风险', args: '--domains "everclaw.com,dynmeow.com"' },
      ],
      outputs: 'product_research 表，evidence 表（VERIFIED/ESTIMATED/AI_JUDGMENT/MISSING/STALE）'
    },
    'sf-decision': {
      name: 'sf-decision',
      desc: '确定性评分引擎、硬性门槛、匹配矩阵、最终裁决',
      commands: [
        { cmd: 'score_product', desc: '产品评分', args: '--json \'{"search_volume":50000,"cpc":2.5,...}\'' },
        { cmd: 'score_domain', desc: '域名评分', args: '--json \'{"semantic_fit":90,"brand_score":85,...}\'' },
        { cmd: 'score_site', desc: '站点评分', args: '--json \'{"validation_score":85,"keyword_coverage":60,...}\'' },
        { cmd: 'match', desc: '产品×域名匹配矩阵', args: '--project 1' },
        { cmd: 'gates', desc: '硬性门槛检查', args: '--json \'{"has_product":true,"business_model":"Affiliate",...}\'' },
        { cmd: 'final', desc: '综合分', args: '--product 88 --domain 94 --site 92' },
      ],
      outputs: 'evaluations 表，decisions 表（GO/CONDITIONAL/NO_GO）'
    },
    'sf-plan': {
      name: 'sf-plan',
      desc: '网站规划包生成：路由、关键词地图、内容计划、技术规格、验收标准',
      commands: [
        { cmd: 'plan', desc: '生成完整规划包', args: '--project 1 --product 5 --domain 3 --out ./website-plan' },
      ],
      outputs: 'website-plan/ 目录（meta.json, route-plan.json, content-plan.csv, technical-spec.md 等）'
    },
    'sf-build': {
      name: 'sf-build',
      desc: 'Pi 任务分派、执行跟踪、验收',
      commands: [
        { cmd: 'build', desc: '生成任务文件树', args: '--project 1 --plan ./website-plan --out ./tasks' },
        { cmd: 'exec', desc: '执行任务', args: '--task 1 --agent codex' },
      ],
      outputs: 'agent_tasks 表，execution_logs 表，tasks/ 目录'
    },
  }

  const detail = skillDetails[selected]

  return (
    <Modal open={show} onClose={onClose} title="技能详情" size="xl">
      <div className="flex gap-6">
        <div className="w-56 flex-shrink-0 border-r border-border-default">
          <nav className="p-4 space-y-1">
            {skills.map(s => (
              <button
                key={s.id}
                onClick={() => setSelected(s.id)}
                className={`w-full text-left p-3 rounded-lg text-sm transition-colors ${
                  selected === s.id ? 'bg-brand-50 text-brand-700 font-medium' : 'text-text-secondary hover:bg-surface-tertiary'
                }`}
              >
                {s.name}
              </button>
            ))}
          </nav>
        </div>
        <div className="flex-1 overflow-y-auto p-4">
          {detail && (
            <div className="space-y-6">
              <div>
                <h3 className="text-lg font-semibold">{detail.name}</h3>
                <p className="text-text-secondary mt-1">{detail.desc}</p>
              </div>

              <div>
                <h4 className="font-medium mb-3 flex items-center gap-2"><Code size={16} /> 可用命令</h4>
                <div className="space-y-2">
                  {detail.commands.map((c: any) => (
                    <div key={c.cmd} className="p-3 bg-surface-secondary rounded-lg border border-border-default">
                      <div className="flex items-center justify-between mb-1">
                        <code className="font-mono text-sm text-brand-600">/skill:{detail.name} {c.cmd}</code>
                        <Button variant="ghost" size="sm" onClick={() => navigator.clipboard.writeText(`/skill:${detail.name} ${c.cmd} ${c.args}`)}>
                          <Copy size={12} />
                        </Button>
                      </div>
                      <p className="text-sm text-text-secondary">{c.desc}</p>
                      <p className="text-xs font-mono text-text-tertiary mt-1">{c.args}</p>
                    </div>
                  ))}
                </div>
              </div>

              <div>
                <h4 className="font-medium mb-3 flex items-center gap-2"><FileText size={16} /> 产出数据</h4>
                <p className="text-sm text-text-secondary">{detail.outputs}</p>
              </div>

              <div className="pt-4 border-t border-border-default">
                <h4 className="font-medium mb-3 flex items-center gap-2"><Settings2 size={16} /> 调用方式</h4>
                <div className="space-y-2 text-sm">
                  <div className="p-3 bg-surface-secondary rounded-lg font-mono"><code>sitefactory-cli score product --json '{}'</code></div>
                  <div className="p-3 bg-surface-secondary rounded-lg font-mono"><code>sitefactory-cli gates --json '{}'</code></div>
                  <div className="p-3 bg-surface-secondary rounded-lg font-mono"><code>pi --mode rpc --extension .agents/skills/sf-research/tools.mjs</code></div>
                  <div className="p-3 bg-surface-secondary rounded-lg font-mono"><code># 或在 AI Workspace 输入: /skill:sf-research product_discovery ...</code></div>
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </Modal>
  )
}