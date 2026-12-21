import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  api,
  type Agent,
  type BalancesResponse,
} from '@/lib/api'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/page-header'
import { PolicyAudit } from '@/components/policy-audit'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'

export function Grants() {
  const queryClient = useQueryClient()
  const [pending, setPending] = useState<Agent | null>(null)
  const grants = useQuery({
    queryKey: ['grants'],
    queryFn: async () => (await api.get<Agent[]>('/api/v1/admin/grants')).data,
  })
  const balances = useQuery({
    queryKey: ['balances'],
    queryFn: async () =>
      (await api.get<BalancesResponse>('/api/v1/admin/balances')).data,
  })
  const canEdit = balances.data?.can_edit ?? false
  const change = useMutation({
    mutationFn: async (agent: Agent) => {
      await api.put('/api/v1/admin/grants', {
        agent_id: agent.agent_id,
        tool: 'enrich_contact',
        granted: !agent.granted,
      })
    },
    onSuccess: async () => {
      toast.success('Grant updated.')
      setPending(null)
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['grants'] }),
        queryClient.invalidateQueries({ queryKey: ['balances'] }),
      ])
    },
    onError: () => toast.error('Could not update the grant.'),
  })

  return (
    <>
      <PageHeader />
      <Main>
        <div className='mb-4'>
          <p className='mb-1 text-sm font-medium text-primary'>ACCESS CONTROL</p>
          <h1 className='text-3xl font-semibold tracking-tight'>Agent access</h1>
          <p className='mt-2 text-muted-foreground'>Choose which agents can make paid calls with the enrich_contact tool.</p>
        </div>
        {grants.isLoading ? (
          <p className='text-sm text-muted-foreground'>Loading grants…</p>
        ) : grants.isError ? (
          <p role='alert' className='text-sm text-destructive'>
            Could not load grants.
          </p>
        ) : !grants.data?.length ? (
          <p className='text-sm text-muted-foreground'>
            No agents are registered yet.
          </p>
        ) : (
          <Card className='gap-0'><CardHeader className='pb-3'><CardTitle>Paid tool access</CardTitle><CardDescription>{grants.data.filter((agent) => agent.granted).length} of {grants.data.length} agents currently enabled</CardDescription></CardHeader><CardContent className='px-0 sm:px-6'><Table>
            <caption className='sr-only'>Agent tool grants</caption>
            <TableHeader>
              <TableRow>
                <TableHead>Agent</TableHead>
                <TableHead>Tenant</TableHead>
                <TableHead>Access</TableHead>
                {canEdit && <TableHead>Change grant</TableHead>}
              </TableRow>
            </TableHeader>
            <TableBody>
              {grants.data.map((agent) => (
                <TableRow key={agent.agent_id}>
                  <TableCell>{agent.agent_id}</TableCell>
                  <TableCell>{agent.tenant_id}</TableCell>
                  <TableCell><Badge variant={agent.granted ? 'secondary' : 'outline'} className={agent.granted ? 'border-emerald-300 bg-emerald-50 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200' : ''}>{agent.granted ? 'Enabled' : 'Revoked'}</Badge></TableCell>
                  {canEdit && (
                    <TableCell>
                      <Button
                        variant='outline'
                        size='sm'
                        onClick={() => setPending(agent)}
                      >
                        {agent.granted ? 'Revoke grant' : 'Restore grant'}
                      </Button>
                    </TableCell>
                  )}
                </TableRow>
              ))}
            </TableBody>
          </Table></CardContent></Card>
        )}
        {balances.data && !canEdit && (
          <p className='mt-3 text-sm text-muted-foreground'>
            Readers can inspect grants. Only an admin can change them.
          </p>
        )}
        {balances.data && (
          <div className='mt-8'>
            <PolicyAudit changes={balances.data.changes} />
          </div>
        )}
      </Main>
      <ConfirmDialog
        open={pending !== null}
        onOpenChange={(open) => {
          if (!open) setPending(null)
        }}
        title={pending?.granted ? 'Revoke grant' : 'Restore grant'}
        desc={
          pending
            ? `${pending.granted ? 'Revoke' : 'Restore'} enrich_contact for ${pending.agent_id}.`
            : ''
        }
        confirmText={pending?.granted ? 'Revoke grant' : 'Restore grant'}
        destructive={pending?.granted}
        isLoading={change.isPending}
        handleConfirm={() => {
          if (pending) change.mutate(pending)
        }}
      />
    </>
  )
}
