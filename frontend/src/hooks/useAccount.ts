import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api, { getErrorMessage } from '@/services/api'
import { useAuthStore } from '@/store/authStore'

interface LinkedAccount {
  provider: string
  email: string
  linkedAt: string
}

interface LinkedAccountsResponse {
  accounts: LinkedAccount[]
}

export function useLinkedAccounts() {
  return useQuery({
    queryKey: ['auth', 'accounts'],
    queryFn: async (): Promise<LinkedAccount[]> => {
      const response = await api.get<LinkedAccountsResponse>('/auth/accounts')
      return response.data.accounts
    },
  })
}

export function useUnlinkAccount() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (provider: string): Promise<void> => {
      await api.delete(`/auth/accounts/${provider}`)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['auth', 'accounts'] })
      queryClient.invalidateQueries({ queryKey: ['auth', 'me'] })
    },
    onError: (error) => {
      console.error('Failed to unlink account:', getErrorMessage(error))
    },
  })
}

export function useDeleteAccount() {
  const logout = useAuthStore((state) => state.logout)

  return useMutation({
    mutationFn: async (): Promise<void> => {
      await api.delete('/auth/account')
    },
    onSuccess: () => {
      logout()
      window.location.href = '/login'
    },
    onError: (error) => {
      console.error('Failed to delete account:', getErrorMessage(error))
    },
  })
}
