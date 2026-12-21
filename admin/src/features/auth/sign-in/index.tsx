import { useState } from 'react'
import { useNavigate, useSearch } from '@tanstack/react-router'
import { Loader2, LogIn } from 'lucide-react'
import { toast } from 'sonner'
import { api, type Operator } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { AuthLayout } from '../auth-layout'

export function SignIn() {
  const { redirect } = useSearch({ from: '/(auth)/sign-in' })
  const [loadingRole, setLoadingRole] = useState<string | null>(null)
  const navigate = useNavigate()
  const { auth } = useAuthStore()

  async function demoSignIn(role: 'admin' | 'reader') {
    setLoadingRole(role)
    try {
      const { data } = await api.post<{ token: string }>(
        '/api/v1/admin/demo-login',
        { role },
      )
      auth.setAccessToken(data.token)
      const me = await api.get<Operator>('/api/v1/admin/me')
      auth.setUser(me.data)
      toast.success(`Signed in as local demo ${role}`)
      await navigate({ to: redirect || '/', replace: true })
    } catch {
      auth.reset()
      toast.error('Start the local Callcap API and try again.')
    } finally {
      setLoadingRole(null)
    }
  }

  return (
    <AuthLayout>
      <Card className='max-w-sm gap-4'>
        <CardHeader>
          <CardTitle className='text-lg tracking-tight'>Reviewer sign in</CardTitle>
          <CardDescription>
            Open the local demo dashboard with one click.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className='grid gap-2 sm:grid-cols-2'>
            <Button disabled={loadingRole !== null} onClick={() => demoSignIn('admin')}>
              {loadingRole === 'admin' ? <Loader2 className='animate-spin' /> : <LogIn />}
              Admin demo
            </Button>
            <Button
              variant='outline'
              disabled={loadingRole !== null}
              onClick={() => demoSignIn('reader')}
            >
              {loadingRole === 'reader' ? <Loader2 className='animate-spin' /> : <LogIn />}
              Reader demo
            </Button>
          </div>
        </CardContent>
      </Card>
    </AuthLayout>
  )
}
