/// <reference types="vite/client" />

export interface Project {
  id: number
  name: string
  market: string
  language: string
  business_model: string
  category: string
  budget: string
  goal: string
  notes: string
  status: string
  created_at: string
  updated_at: string
}

export interface Product {
  id: number
  name: string
  category: string
  target_market: string
  target_users: string
  core_need: string
  commission_pct: number
  business_model: string
  keywords: string
  status: string
}

export interface Domain {
  id: number
  domain: string
  registered: number
  ownership: string
  tld: string
  history_status: string
  trademark_risk: number
  expected_market: string
  notes: string
}

export interface AgentTask {
  id: number
  project_id: number
  kind: string
  agent: string
  title: string
  prompt: string
  status: string
  result: string
  skill: string
  phase: string
  task_key: string
  priority: number
  depends_on: string
  plan_dir: string
  created_at: string
  updated_at: string
}

export interface PipelineResponse {
  status: string
  project_id: number
  plan: string
  task_directory: string
  final_score: number
  tasks: AgentTask[]
}

export interface EvaluationRow {
  id: number
  project_id: number
  product_id: number
  domain_id: number
  rules_version: string
  product_score: number
  domain_score: number
  site_score: number
  final_score: number
  verdict: string
  created_at: string
  project_name: string
  project_status: string
}

export interface MatchRow {
  product_id: number
  product_name: string
  domain_id: number
  domain: string
  domain_score: number
  match_score: number
  explanation: string
}

const base = import.meta.env.VITE_API_BASE ?? '/api'
const apiRoot = base.endsWith('/api') ? base : `${base}/api`

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${apiRoot}${path}`, {
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
    ...init,
  })
  if (!response.ok) {
    const body = await response.text()
    throw new Error(`${response.status}: ${body || response.statusText}`)
  }
  return response.json() as Promise<T>
}

export const api = {
  listProjects: () => request<Project[]>('/v1/projects'),
  createProject: (project: Partial<Project>) => request<Project>('/v1/projects', { method: 'POST', body: JSON.stringify(project) }),
  listProducts: () => request<Product[]>('/v1/products'),
  createProduct: (product: Partial<Product>) => request<Product>('/v1/products', { method: 'POST', body: JSON.stringify(product) }),
  listDomains: () => request<Domain[]>('/v1/domains'),
  importDomains: (domains: string[]) => request<{ inserted: number }>('/v1/domains/import', { method: 'POST', body: JSON.stringify({ domains }) }),
  listTasks: () => request<AgentTask[]>('/v1/tasks'),
  listEvaluations: () => request<EvaluationRow[]>('/v1/evaluations'),
  evaluationDetail: (id: number) => request<EvaluationRow & { detail: string }>(`/v1/evaluations/${id}`),
  matchMatrix: () => request<{ matches: MatchRow[]; count: number }>('/v1/match'),
  listProjectTasks: (projectId: number) => request<AgentTask[]>(`/v1/projects/${projectId}/tasks`),
  startPipeline: (projectId: number, payload: { product_id: number; domain_id: number; output_dir?: string; stack?: string }) => request<PipelineResponse>(`/v1/projects/${projectId}/pipeline`, { method: 'POST', body: JSON.stringify(payload) }),
  runTask: (id: number) => request<{ status: string; task_id: number }>(`/v1/tasks/${id}/run`, { method: 'POST' }),
  score: (kind: 'product' | 'domain' | 'site', values: Record<string, unknown>) => request(`/v1/score/${kind}`, { method: 'POST', body: JSON.stringify(values) }),
  gates: (values: Record<string, unknown>) => request('/v1/gates', { method: 'POST', body: JSON.stringify(values) }),
  providerStatus: () => request<Array<{ name: string; enabled: boolean; available: boolean; reason?: string }>>('/v1/provider-status'),
}
