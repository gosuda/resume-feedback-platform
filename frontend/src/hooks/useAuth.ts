import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import api from '@/services/api'
import { useAuthStore, User } from '@/store/authStore'

export function useCurrentUser() {
  const { token, isAuthenticated } = useAuthStore()

  return useQuery({
    queryKey: ['currentUser'],
    queryFn: async (): Promise<User> => {
      const response = await api.get('/auth/me')
      return response.data
    },
    enabled: isAuthenticated && !!token,
    staleTime: 1000 * 60 * 5, // 5 minutes
  })
}

export function useLogout() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const logout = useAuthStore((state) => state.logout)

  return useMutation({
    mutationFn: async () => {
      await api.post('/auth/logout')
    },
    onSettled: () => {
      logout()
      queryClient.clear()
      navigate('/login')
    },
  })
}

export function useAuth() {
  const { user, token, isAuthenticated, setAuth } = useAuthStore()
  const currentUserQuery = useCurrentUser()
  const logoutMutation = useLogout()

  return {
    user: currentUserQuery.data ?? user,
    token,
    isAuthenticated,
    isLoading: currentUserQuery.isLoading,
    setAuth,
    logout: logoutMutation.mutate,
    isLoggingOut: logoutMutation.isPending,
  }
}
