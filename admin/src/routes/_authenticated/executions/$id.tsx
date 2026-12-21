import { createFileRoute } from '@tanstack/react-router'
import { ExecutionShowPage } from '@/features/executions/show'

export const Route = createFileRoute('/_authenticated/executions/$id')({
  component: ExecutionShowPage,
})
