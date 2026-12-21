import { Link, getRouteApi } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { api, type ExecutionPage } from '@/lib/api'
import { money, utc } from '@/lib/format'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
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

const route = getRouteApi('/_authenticated/executions/')

export function Executions() {
  const search = route.useSearch()
  const navigate = route.useNavigate()
  const executions = useQuery({
    queryKey: ['executions', search],
    queryFn: async () =>
      (
        await api.get<ExecutionPage>('/api/v1/admin/executions', {
          params: {
            tenant: search.tenant || undefined,
            status: search.status || undefined,
            id: search.id || undefined,
            page: search.page || 1,
          },
        })
      ).data,
  })

  return (
    <>
      <PageHeader />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>
            Execution history
          </h1>
          <p className='text-muted-foreground'>
            Filter the ledger by tenant, outcome, or execution ID.
          </p>
        </div>
        <form
          className='mb-6 grid gap-3 md:grid-cols-4'
          onSubmit={(event) => {
            event.preventDefault()
            const form = new FormData(event.currentTarget)
            void navigate({
              search: {
                tenant: String(form.get('tenant') ?? ''),
                status: String(form.get('status') ?? ''),
                id: String(form.get('id') ?? ''),
                page: 1,
              },
            })
          }}
        >
          <div className='flex flex-col gap-1'>
            <Label htmlFor='tenant'>Tenant</Label>
            <Input id='tenant' name='tenant' defaultValue={search.tenant} />
          </div>
          <div className='flex flex-col gap-1'>
            <Label htmlFor='status'>Outcome</Label>
            <Select
              name='status'
              defaultValue={search.status || 'any'}
              onValueChange={(value) => {
                const input = document.getElementById(
                  'status-value'
                ) as HTMLInputElement | null
                if (input) input.value = value === 'any' ? '' : value
              }}
            >
              <SelectTrigger id='status' aria-label='Outcome'>
                <SelectValue placeholder='Any outcome' />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value='any'>Any outcome</SelectItem>
                <SelectItem value='held'>Held</SelectItem>
                <SelectItem value='succeeded'>Succeeded</SelectItem>
                <SelectItem value='rejected'>Rejected</SelectItem>
                <SelectItem value='budget_exceeded'>Budget exceeded</SelectItem>
              </SelectContent>
            </Select>
            <input
              id='status-value'
              type='hidden'
              name='status'
              defaultValue={search.status}
            />
          </div>
          <div className='flex flex-col gap-1'>
            <Label htmlFor='id'>Execution ID</Label>
            <Input id='id' name='id' defaultValue={search.id} />
          </div>
          <div className='flex items-end'>
            <Button type='submit'>Filter ledger</Button>
          </div>
        </form>
        {executions.isLoading ? (
          <p className='text-sm text-muted-foreground'>Loading executions…</p>
        ) : executions.isError ? (
          <p role='alert' className='text-sm text-destructive'>
            Could not load executions.
          </p>
        ) : !executions.data?.data.length ? (
          <p className='text-sm text-muted-foreground'>
            No executions match these filters.
          </p>
        ) : (
          <Table>
            <caption className='sr-only'>Paginated execution ledger</caption>
            <TableHeader>
              <TableRow>
                <TableHead>Execution</TableHead>
                <TableHead>Tenant</TableHead>
                <TableHead>Agent</TableHead>
                <TableHead>Outcome</TableHead>
                <TableHead>Price</TableHead>
                <TableHead>When (UTC)</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {executions.data.data.map((row) => (
                <TableRow key={row.id}>
                  <TableCell>
                    <Link
                      to='/executions/$id'
                      params={{ id: row.id }}
                      className='underline underline-offset-2'
                    >
                      {row.id}
                    </Link>
                  </TableCell>
                  <TableCell>{row.tenant_id}</TableCell>
                  <TableCell>{row.agent_id}</TableCell>
                  <TableCell>{row.status}</TableCell>
                  <TableCell>{money(row.price)}</TableCell>
                  <TableCell>{utc(row.created_at)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
        {executions.data && executions.data.last_page > 1 && (
          <div className='mt-4 flex gap-2'>
            <Button
              variant='outline'
              disabled={executions.data.current_page <= 1}
              onClick={() =>
                void navigate({
                  search: (prev) => ({
                    ...prev,
                    page: Math.max(1, (prev.page || 1) - 1),
                  }),
                })
              }
            >
              Previous
            </Button>
            <Button
              variant='outline'
              disabled={executions.data.current_page >= executions.data.last_page}
              onClick={() =>
                void navigate({
                  search: (prev) => ({
                    ...prev,
                    page: (prev.page || 1) + 1,
                  }),
                })
              }
            >
              Next
            </Button>
          </div>
        )}
      </Main>
    </>
  )
}
