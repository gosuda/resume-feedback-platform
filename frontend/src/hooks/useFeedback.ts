import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api, { getErrorMessage } from '@/services/api'
import type { OverallFeedback, CreateFeedbackRequest } from '@/types/api'

interface FeedbackResponse {
  feedback: OverallFeedback[]
}

export function useFeedback(packageId: string, targetType?: string) {
  return useQuery({
    queryKey: ['feedback', packageId, targetType],
    queryFn: async (): Promise<OverallFeedback[]> => {
      const params = targetType ? { targetType } : {}
      const response = await api.get<FeedbackResponse>(
        `/packages/${packageId}/feedback`,
        { params }
      )
      return response.data.feedback
    },
    enabled: !!packageId,
  })
}

export function useCreateFeedback(packageId: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: CreateFeedbackRequest): Promise<OverallFeedback> => {
      const response = await api.post<OverallFeedback>(
        `/packages/${packageId}/feedback`,
        data
      )
      return response.data
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['feedback', packageId] })
      queryClient.invalidateQueries({ queryKey: ['package', packageId] })
    },
    onError: (error) => {
      console.error('Failed to create feedback:', getErrorMessage(error))
    },
  })
}
