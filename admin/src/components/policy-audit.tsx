import type { PolicyChange } from '@/lib/api'
import { utc } from '@/lib/format'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'

export function PolicyAudit({ changes }: { changes: PolicyChange[] }) {
  return (
    <section aria-labelledby='policy-audit' className='space-y-3'>
      <h2 id='policy-audit' className='text-lg font-medium'>
        Policy changes
      </h2>
      {changes.length === 0 ? (
        <p className='text-sm text-muted-foreground'>
          No grant or limit changes have been recorded yet.
        </p>
      ) : (
        <Table>
          <TableCaptionHidden />
          <TableHeader>
            <TableRow>
              <TableHead>When (UTC)</TableHead>
              <TableHead>Actor</TableHead>
              <TableHead>Change</TableHead>
              <TableHead>Target</TableHead>
              <TableHead>Previous → next</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {changes.map((change, index) => (
              <TableRow key={`${change.created_at}-${index}`}>
                <TableCell>{utc(change.created_at)}</TableCell>
                <TableCell>{change.actor}</TableCell>
                <TableCell>{change.kind}</TableCell>
                <TableCell>{change.target}</TableCell>
                <TableCell>
                  {change.previous} → {change.next}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </section>
  )
}

function TableCaptionHidden() {
  return <caption className='sr-only'>Recent grant and limit changes</caption>
}
