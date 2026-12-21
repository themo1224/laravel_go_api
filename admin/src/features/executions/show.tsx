import { Link, getRouteApi } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { api, type ExecutionShow } from '@/lib/api'
import { money, utc } from '@/lib/format'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/page-header'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'

const route = getRouteApi('/_authenticated/executions/$id')

export function ExecutionShowPage() {
  const { id } = route.useParams()
  const detail = useQuery({
    queryKey: ['execution', id],
    queryFn: async () =>
      (await api.get<ExecutionShow>(`/api/v1/admin/executions/${id}`)).data,
  })

  return (
    <>
      <PageHeader />
      <Main>
        <p className='mb-4'>
          <Link to='/executions' className='text-sm underline underline-offset-2'>
            Back to ledger
          </Link>
        </p>
        {detail.isLoading ? (
          <p className='text-sm text-muted-foreground'>Loading execution…</p>
        ) : detail.isError || !detail.data ? (
          <p role='alert' className='text-sm text-destructive'>
            Could not load this execution.
          </p>
        ) : (
          <ExecutionDetailView data={detail.data} />
        )}
      </Main>
    </>
  )
}

function ExecutionDetailView({ data }: { data: ExecutionShow }) {
  const execution = data.execution
  return (
    <div className='space-y-6'>
      <div className='flex flex-wrap items-center gap-3'><Badge variant={execution.status === 'succeeded' ? 'secondary' : execution.status === 'held' ? 'outline' : 'destructive'} className='capitalize'>{execution.status.replace(/_/g, ' ')}</Badge><h1 className='break-all text-2xl font-semibold tracking-tight'>{execution.id}</h1></div>
      <Card><CardHeader><CardTitle>Decision details</CardTitle><CardDescription>{execution.reason.replace(/_/g, ' ')}</CardDescription></CardHeader><CardContent>
        <dl className='grid grid-cols-[8rem_1fr] gap-y-2 text-sm'>
          <dt className='text-muted-foreground'>Tenant</dt>
          <dd>{execution.tenant_id}</dd>
          <dt className='text-muted-foreground'>Agent</dt>
          <dd>{execution.agent_id}</dd>
          <dt className='text-muted-foreground'>Tool</dt>
          <dd>{execution.tool}</dd>
          <dt className='text-muted-foreground'>Period</dt>
          <dd>{execution.period}</dd>
          <dt className='text-muted-foreground'>When (UTC)</dt>
          <dd>{utc(execution.created_at)}</dd>
          <dt className='text-muted-foreground'>Decision</dt>
          <dd className='capitalize'>{execution.status.replace(/_/g, ' ')} · {execution.reason.replace(/_/g, ' ')}</dd>
          <dt className='text-muted-foreground'>Original price</dt>
          <dd>{money(execution.price)}</dd>
        </dl>
      </CardContent></Card>
      <Card><CardHeader><CardTitle>Hold and settlement</CardTitle><CardDescription>Ledger movements recorded for this execution</CardDescription></CardHeader><CardContent>
        {execution.ledger.length === 0 ? (
          <p className='text-sm text-muted-foreground'>
            No ledger movements were recorded for this execution.
          </p>
        ) : (
          <Table>
            <caption className='sr-only'>
              Ledger movements for this execution
            </caption>
            <TableHeader>
              <TableRow>
                <TableHead>Event</TableHead>
                <TableHead>Held delta</TableHead>
                <TableHead>Spent delta</TableHead>
                <TableHead>When (UTC)</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {execution.ledger.map((row) => (
                <TableRow key={row.event}>
                  <TableCell>{row.event}</TableCell>
                  <TableCell>{money(row.held_delta)}</TableCell>
                  <TableCell>{money(row.spent_delta)}</TableCell>
                  <TableCell>{utc(row.created_at)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </CardContent></Card>
      {execution.status === 'held' && (
        <section
          aria-labelledby='next-action'
          className='rounded-xl border border-amber-300 bg-amber-50 p-5 dark:border-amber-800 dark:bg-amber-950'
        >
          <h2 id='next-action' className='text-lg font-medium'>
            Next action
          </h2>
          <p className='mt-2 text-sm'>{data.next_action}</p>
          {data.receipt ? (
            <p className='mt-2 text-sm'>
              Receipt status: {data.receipt.status}. Charged{' '}
              {money(data.receipt.charged_cents)}.
            </p>
          ) : (
            <p className='mt-2 text-sm'>
              Receipt lookup: {data.lookup_error ?? 'no receipt yet'}.
            </p>
          )}
          <p className='mt-2 text-sm'>
            Follow the stuck-hold procedure. The browser never releases a hold.
          </p>
        </section>
      )}
    </div>
  )
}
