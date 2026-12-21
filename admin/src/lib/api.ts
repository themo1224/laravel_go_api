import axios, { AxiosError } from 'axios'
import { useAuthStore } from '@/stores/auth-store'

export type {
  Agent,
  Balance,
  BalancesResponse,
  ExecutionDetail,
  ExecutionPage,
  ExecutionRow,
  ExecutionShow,
  Movement,
  Operator,
  OverviewResponse,
  PolicyChange,
} from '@/lib/types'

export const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || 'http://127.0.0.1:8000',
  headers: { Accept: 'application/json' },
})

api.interceptors.request.use((config) => {
  const token = useAuthStore.getState().auth.accessToken
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().auth.reset()
    }
    return Promise.reject(error)
  }
)

export function apiReason(error: unknown): string {
  if (error instanceof AxiosError) {
    const reason = error.response?.data?.reason
    if (typeof reason === 'string' && reason.length > 0) {
      return reason
    }
  }
  return 'request_failed'
}
