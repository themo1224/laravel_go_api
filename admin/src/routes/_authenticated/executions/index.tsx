import { z } from 'zod'
import { createFileRoute } from '@tanstack/react-router'
import { Executions } from '@/features/executions'

const searchSchema = z.object({
  tenant: z.string().optional().default(''),
  status: z.string().optional().default(''),
  id: z.string().optional().default(''),
  page: z.coerce.number().optional().default(1),
})

export const Route = createFileRoute('/_authenticated/executions/')({
  validateSearch: searchSchema,
  component: Executions,
})
