import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, type RenderResult } from 'vitest-browser-react'
import { type Locator, userEvent } from 'vitest/browser'
import { UserAuthForm } from './user-auth-form'

const navigate = vi.fn()
const setUserMock = vi.fn()
const setAccessTokenMock = vi.fn()
const resetMock = vi.fn()
const getMock = vi.fn()

vi.mock('@/stores/auth-store', () => ({
  useAuthStore: () => ({
    auth: {
      setUser: setUserMock,
      setAccessToken: setAccessTokenMock,
      reset: resetMock,
    },
  }),
}))

vi.mock('@/lib/api', () => ({
  api: {
    get: (...args: unknown[]) => getMock(...args),
  },
}))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useNavigate: () => navigate,
  }
})

describe('UserAuthForm', () => {
  let screen: RenderResult
  let tokenInput: Locator
  let signInButton: Locator

  beforeEach(async () => {
    vi.clearAllMocks()
    screen = await render(<UserAuthForm />)
    tokenInput = screen.getByLabelText(/^Operator token$/i)
    signInButton = screen.getByRole('button', { name: /^Sign in$/i })
  })

  it('renders the operator token field', async () => {
    await expect.element(tokenInput).toBeInTheDocument()
    await expect.element(signInButton).toBeInTheDocument()
  })

  it('shows a validation message when submitting an empty form', async () => {
    await userEvent.click(signInButton)
    await expect
      .element(screen.getByText('Paste the operator token.'))
      .toBeInTheDocument()
  })

  it('authenticates and navigates to the dashboard on success', async () => {
    getMock.mockResolvedValue({ data: { id: 'admin', role: 'admin' } })
    await userEvent.fill(tokenInput, 'admin-token')
    await userEvent.click(signInButton)

    await vi.waitFor(() => expect(setUserMock).toHaveBeenCalledOnce())
    expect(setAccessTokenMock).toHaveBeenCalledWith('admin-token')
    expect(setUserMock).toHaveBeenCalledWith({ id: 'admin', role: 'admin' })
    await vi.waitFor(() =>
      expect(navigate).toHaveBeenCalledWith({ to: '/', replace: true })
    )
  })
})
