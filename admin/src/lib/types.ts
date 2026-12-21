export type Operator = {
  id: string
  role: 'admin' | 'reader'
}

export type Balance = {
  tenant_id: string
  period: string
  cap: number
  held: number
  spent: number
  available: number
}

export type PolicyChange = {
  actor: string
  kind: string
  target: string
  previous: string
  next: string
  created_at: string
}

export type Agent = {
  agent_id: string
  tenant_id: string
  granted: boolean
}

export type ExecutionRow = {
  id: string
  tenant_id: string
  agent_id: string
  period: string
  status: string
  price: number
  created_at: string
  lookup_error: string | null
}

export type Movement = {
  event: string
  held_delta: number
  spent_delta: number
  created_at: string
}

export type ExecutionDetail = ExecutionRow & {
  tool: string
  reason: string
  ledger: Movement[]
}

export type BalancesResponse = {
  balances: Balance[]
  changes: PolicyChange[]
  can_edit: boolean
}

export type DailySpend = { date: string; spent_cents: number }

export type OverviewResponse = {
  period: string
  periods: string[]
  balances: Balance[]
  daily_spend: DailySpend[]
  changes: PolicyChange[]
  can_edit: boolean
  can_edit_limits: boolean
}

export type ExecutionPage = {
  data: ExecutionRow[]
  current_page: number
  last_page: number
  total: number
}

export type ExecutionShow = {
  execution: ExecutionDetail
  receipt: { status: string; charged_cents: number } | null
  lookup_error: string | null
  next_action: string | null
}
