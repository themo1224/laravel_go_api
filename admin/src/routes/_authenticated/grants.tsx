import { createFileRoute } from '@tanstack/react-router'
import { Grants } from '@/features/grants'

export const Route = createFileRoute('/_authenticated/grants')({
  component: Grants,
})
