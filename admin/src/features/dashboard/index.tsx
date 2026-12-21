import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { Activity, CircleDollarSign, LockKeyhole, Wallet } from 'lucide-react'
import { toast } from 'sonner'
import { api, apiReason, type OverviewResponse } from '@/lib/api'
import { money } from '@/lib/format'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/page-header'
import { PolicyAudit } from '@/components/policy-audit'

export function Dashboard() {
  const queryClient = useQueryClient()
  const [period, setPeriod] = useState('')
  const overview = useQuery({
    queryKey: ['overview', period],
    queryFn: async () => (await api.get<OverviewResponse>('/api/v1/admin/overview', { params: period ? { period } : {} })).data,
  })
  const data = overview.data
  if (data && !period) setPeriod(data.period)
  const rows = data?.balances.filter((row) => row.period === (period || data?.period)) ?? []
  const cap = rows.reduce((sum, row) => sum + row.cap, 0)
  const spent = rows.reduce((sum, row) => sum + row.spent, 0)
  const held = rows.reduce((sum, row) => sum + row.held, 0)
  const available = rows.reduce((sum, row) => sum + row.available, 0)
  const used = cap > 0 ? Math.min(100, Math.round(((spent + held) / cap) * 100)) : 0

  return <>
    <PageHeader />
    <Main>
      <div className='mb-7 flex flex-wrap items-end justify-between gap-4'>
        <div><p className='mb-1 text-sm font-medium text-primary'>BILLING CONTROL</p><h1 className='text-3xl font-semibold tracking-tight'>Spend overview</h1><p className='mt-2 text-muted-foreground'>See what has settled, what is held, and how much room remains.</p></div>
        {data?.periods.length ? <div className='w-44'><Label htmlFor='period'>Billing period</Label><Select value={period || data.period} onValueChange={setPeriod}><SelectTrigger id='period' aria-label='Billing period'><SelectValue /></SelectTrigger><SelectContent>{data.periods.map((item) => <SelectItem key={item} value={item}>{item}</SelectItem>)}</SelectContent></Select></div> : null}
      </div>
      {overview.isLoading ? <p className='text-sm text-muted-foreground'>Loading spend data…</p> : overview.isError ? <p role='alert' className='text-sm text-destructive'>Could not load spend overview.</p> : !rows.length ? <Card><CardContent className='py-8 text-sm text-muted-foreground'>No tenant budgets are configured for this period.</CardContent></Card> : <>
        <div className='mb-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-4'>
          <Metric title='Monthly limit' value={money(cap)} icon={<CircleDollarSign />} detail={`${rows.length} tenant budget${rows.length === 1 ? '' : 's'}`} />
          <Metric title='Settled spend' value={money(spent)} icon={<Activity />} detail={`${used}% of limit committed`} tone='teal' />
          <Metric title='Held for calls' value={money(held)} icon={<LockKeyhole />} detail='Reserved while calls finish' tone='amber' />
          <Metric title='Available' value={money(available)} icon={<Wallet />} detail='Remaining after holds and spend' tone='green' />
        </div>
        <div className='mb-5 grid gap-5 xl:grid-cols-[minmax(0,1.65fr)_minmax(260px,0.8fr)]'>
          <Card className='gap-3'><CardHeader className='pb-0'><CardTitle>Spend over time</CardTitle><CardDescription>Settled charges by day · UTC</CardDescription></CardHeader><CardContent className='h-[270px] pr-4 pt-3'>
            <ResponsiveContainer width='100%' height='100%'><AreaChart data={data?.daily_spend ?? []} margin={{ top: 8, right: 8, bottom: 0, left: 0 }}><defs><linearGradient id='spendFill' x1='0' y1='0' x2='0' y2='1'><stop offset='0%' stopColor='var(--primary)' stopOpacity={0.28} /><stop offset='95%' stopColor='var(--primary)' stopOpacity={0.02} /></linearGradient></defs><CartesianGrid strokeDasharray='3 3' vertical={false} stroke='var(--border)' /><XAxis dataKey='date' tickFormatter={(value: string) => value.slice(-2)} tickLine={false} axisLine={false} minTickGap={20} /><YAxis tickFormatter={(value: number) => money(value)} tickLine={false} axisLine={false} width={66} /><Tooltip formatter={(value) => [money(Number(value)), 'Settled spend']} labelFormatter={(label) => `UTC ${label}`} /><Area type='monotone' dataKey='spent_cents' stroke='var(--primary)' strokeWidth={2.5} fill='url(#spendFill)' /></AreaChart></ResponsiveContainer>
          </CardContent></Card>
          <Card><CardHeader><CardTitle>Budget health</CardTitle><CardDescription>Current month commitments</CardDescription></CardHeader><CardContent><div className='mb-2 flex items-baseline justify-between'><span className='text-3xl font-semibold'>{cap ? `${used}%` : '—'}</span><Badge variant={used >= 90 ? 'destructive' : 'secondary'}>{cap ? (used >= 90 ? 'Near limit' : 'On track') : 'No cap'}</Badge></div><div className='h-2 overflow-hidden rounded-full bg-muted'><div className={`h-full rounded-full ${used >= 90 ? 'bg-destructive' : 'bg-primary'}`} style={{ width: `${used}%` }} /></div><p className='mt-3 text-sm text-muted-foreground'>{money(spent + held)} committed of {money(cap)} total.</p></CardContent></Card>
        </div>
        <Card className='mb-5'><CardHeader className='pb-3'><CardTitle>Tenant budgets</CardTitle><CardDescription>Limits and usage for {period || data?.period}</CardDescription></CardHeader><CardContent className='px-0 sm:px-6'><Table><caption className='sr-only'>Tenant budget usage</caption><TableHeader><TableRow><TableHead>Tenant</TableHead><TableHead>Monthly limit</TableHead><TableHead>Spent</TableHead><TableHead>Held</TableHead><TableHead>Available</TableHead><TableHead>Usage</TableHead>{data?.can_edit_limits && <TableHead>Manage</TableHead>}</TableRow></TableHeader><TableBody>{rows.map((row) => { const pct = row.cap > 0 ? Math.min(100, Math.round(((row.spent + row.held) / row.cap) * 100)) : 0; return <TableRow key={`${row.tenant_id}-${row.period}`}><TableCell className='font-medium'>{row.tenant_id}</TableCell><TableCell>{money(row.cap)}</TableCell><TableCell>{money(row.spent)}</TableCell><TableCell>{money(row.held)}</TableCell><TableCell>{money(row.available)}</TableCell><TableCell className='min-w-32'><div className='flex items-center gap-2'><div className='h-1.5 flex-1 rounded-full bg-muted'><div className={`h-full rounded-full ${pct >= 90 ? 'bg-destructive' : 'bg-primary'}`} style={{ width: `${pct}%` }} /></div><span className='w-9 text-right text-xs text-muted-foreground'>{pct}%</span></div></TableCell>{data?.can_edit_limits && <TableCell><LimitForm tenant={row.tenant_id} period={row.period} cap={row.cap} onSaved={() => queryClient.invalidateQueries({ queryKey: ['overview'] })} /></TableCell>}</TableRow> })}</TableBody></Table></CardContent></Card>
        {!data?.can_edit && <p className='mb-5 text-sm text-muted-foreground'>Read only access · an admin can change tenant limits.</p>}
        {data?.changes && <PolicyAudit changes={data.changes} />}
      </>}
    </Main>
  </>
}

function Metric({ title, value, icon, detail, tone }: { title: string; value: string; icon: React.ReactNode; detail: string; tone?: 'teal' | 'amber' | 'green' }) {
  const color = tone === 'amber' ? 'text-amber-600 bg-amber-500/10' : tone === 'green' ? 'text-emerald-700 bg-emerald-500/10' : 'text-primary bg-primary/10'
  return <Card className='gap-3 py-5'><CardHeader className='flex flex-row items-center justify-between gap-2 px-5 pb-0'><CardDescription>{title}</CardDescription><div className={`rounded-lg p-2 ${color}`}>{icon}</div></CardHeader><CardContent className='px-5'><p className='text-2xl font-semibold tracking-tight'>{value}</p><p className='mt-1 text-xs text-muted-foreground'>{detail}</p></CardContent></Card>
}

function LimitForm({ tenant, period, cap, onSaved }: { tenant: string; period: string; cap: number; onSaved: () => void }) {
  const [value, setValue] = useState(String(cap))
  const [error, setError] = useState('')
  const save = useMutation({ mutationFn: async () => { await api.put(`/api/v1/admin/tenants/${tenant}/limit`, { limit_cents: Number(value) }) }, onSuccess: () => { setError(''); toast.success('Limit updated.'); onSaved() }, onError: (err) => { const reason = apiReason(err); setError(reason === 'limit_below_usage' ? 'Limit cannot be below held plus spent funds.' : 'Could not update the limit.') } })
  return <form className='flex items-center gap-2' onSubmit={(event) => { event.preventDefault(); save.mutate() }}><Label htmlFor={`limit-${tenant}-${period}`} className='sr-only'>Limit for {tenant} in cents</Label><Input id={`limit-${tenant}-${period}`} aria-label={`Limit for ${tenant} (cents)`} type='number' min={0} className='w-24' value={value} onChange={(event) => setValue(event.target.value)} />{error && <span role='alert' className='sr-only'>{error}</span>}<Button type='submit' size='sm' variant='outline' disabled={save.isPending}>Save</Button></form>
}
