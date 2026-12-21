import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { api, apiReason, type BalancesResponse } from '@/lib/api'
import { money } from '@/lib/format'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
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
import { PolicyAudit } from '@/components/policy-audit'

export function Dashboard() {
  const queryClient = useQueryClient()
  const balances = useQuery({
    queryKey: ['balances'],
    queryFn: async () =>
      (await api.get<BalancesResponse>('/api/v1/admin/balances')).data,
  })

  return (
    <>
      <PageHeader />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>
            Balances and limits
          </h1>
          <p className='text-muted-foreground'>
            Current UTC month caps, holds, and available funds.
          </p>
        </div>
        {balances.isLoading ? (
          <p className='text-sm text-muted-foreground'>Loading balances…</p>
        ) : balances.isError ? (
          <p role='alert' className='text-sm text-destructive'>
            Could not load balances.
          </p>
        ) : !balances.data?.balances.length ? (
          <p className='text-sm text-muted-foreground'>
            No tenants are configured yet. Seed the disposable demo data to
            review balances.
          </p>
        ) : (
          <Table>
            <caption className='sr-only'>Tenant period balances</caption>
            <TableHeader>
              <TableRow>
                <TableHead>Tenant</TableHead>
                <TableHead>Period</TableHead>
                <TableHead>Cap</TableHead>
                <TableHead>Held</TableHead>
                <TableHead>Spent</TableHead>
                <TableHead>Available</TableHead>
                {balances.data.can_edit && <TableHead>Set limit</TableHead>}
              </TableRow>
            </TableHeader>
            <TableBody>
              {balances.data.balances.map((row) => (
                <TableRow key={`${row.tenant_id}-${row.period}`}>
                  <TableCell>{row.tenant_id}</TableCell>
                  <TableCell>{row.period}</TableCell>
                  <TableCell>{money(row.cap)}</TableCell>
                  <TableCell>{money(row.held)}</TableCell>
                  <TableCell>{money(row.spent)}</TableCell>
                  <TableCell>{money(row.available)}</TableCell>
                  {balances.data.can_edit && (
                    <TableCell>
                      <LimitForm
                        tenant={row.tenant_id}
                        period={row.period}
                        cap={row.cap}
                        onSaved={() =>
                          queryClient.invalidateQueries({
                            queryKey: ['balances'],
                          })
                        }
                      />
                    </TableCell>
                  )}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
        {balances.data && !balances.data.can_edit && (
          <p className='mt-3 text-sm text-muted-foreground'>
            Readers can inspect balances. Only an admin can change a limit.
          </p>
        )}
        {balances.data && (
          <div className='mt-8'>
            <PolicyAudit changes={balances.data.changes} />
          </div>
        )}
      </Main>
    </>
  )
}

function LimitForm({
  tenant,
  period,
  cap,
  onSaved,
}: {
  tenant: string
  period: string
  cap: number
  onSaved: () => void
}) {
  const [value, setValue] = useState(String(cap))
  const [error, setError] = useState('')
  const save = useMutation({
    mutationFn: async () => {
      await api.put(`/api/v1/admin/tenants/${tenant}/limit`, {
        limit_cents: Number(value),
      })
    },
    onSuccess: () => {
      setError('')
      toast.success('Limit updated.')
      onSaved()
    },
    onError: (err) => {
      const reason = apiReason(err)
      setError(
        reason === 'limit_below_usage'
          ? 'The limit cannot be below held plus spent funds.'
          : 'Could not update the limit.'
      )
    },
  })

  return (
    <form
      className='flex flex-wrap items-end gap-2'
      onSubmit={(event) => {
        event.preventDefault()
        save.mutate()
      }}
    >
      <div className='flex flex-col gap-1'>
        <Label htmlFor={`limit-${tenant}-${period}`}>
          Limit for {tenant} (cents)
        </Label>
        <Input
          id={`limit-${tenant}-${period}`}
          type='number'
          min={0}
          className='w-28'
          value={value}
          onChange={(event) => setValue(event.target.value)}
        />
        {error && (
          <p role='alert' className='text-xs text-destructive'>
            {error}
          </p>
        )}
      </div>
      <Button type='submit' size='sm' disabled={save.isPending}>
        Save
      </Button>
    </form>
  )
}
