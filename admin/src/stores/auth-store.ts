import { create } from 'zustand'
import type { Operator } from '@/lib/types'

const TOKEN_KEY = 'callcap.operator.token'

function readToken(): string {
  try {
    return sessionStorage.getItem(TOKEN_KEY) ?? ''
  } catch {
    return ''
  }
}

function writeToken(token: string) {
  try {
    if (token) {
      sessionStorage.setItem(TOKEN_KEY, token)
    } else {
      sessionStorage.removeItem(TOKEN_KEY)
    }
  } catch {
    // Ignore storage failures in restricted environments.
  }
}

interface AuthState {
  auth: {
    user: Operator | null
    setUser: (user: Operator | null) => void
    accessToken: string
    setAccessToken: (accessToken: string) => void
    resetAccessToken: () => void
    reset: () => void
  }
}

export const useAuthStore = create<AuthState>()((set) => ({
  auth: {
    user: null,
    setUser: (user) =>
      set((state) => ({ ...state, auth: { ...state.auth, user } })),
    accessToken: typeof sessionStorage === 'undefined' ? '' : readToken(),
    setAccessToken: (accessToken) =>
      set((state) => {
        writeToken(accessToken)
        return { ...state, auth: { ...state.auth, accessToken } }
      }),
    resetAccessToken: () =>
      set((state) => {
        writeToken('')
        return { ...state, auth: { ...state.auth, accessToken: '' } }
      }),
    reset: () =>
      set((state) => {
        writeToken('')
        return {
          ...state,
          auth: { ...state.auth, user: null, accessToken: '' },
        }
      }),
  },
}))
