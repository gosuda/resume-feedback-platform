import { useQuery } from '@tanstack/react-query'
import api from '@/services/api'
import type { Comment, OverallFeedback } from '@/types/api'

interface ReceivedFeedbackPackage {
  packageId: string
  packageTitle?: string
  comments: Comment[]
  feedback: OverallFeedback[]
}

interface ReceivedFeedbackResponse {
  packages: ReceivedFeedbackPackage[]
}

interface GivenComment {
  id: string
  content: string
  createdAt: string
}

interface GivenFeedback {
  id: string
  targetType: string
  content: string
  createdAt: string
}

interface GivenFeedbackResponse {
  comments: GivenComment[]
  feedback: GivenFeedback[]
}

export function useReceivedFeedback() {
  return useQuery({
    queryKey: ['profile', 'feedback', 'received'],
    queryFn: async (): Promise<ReceivedFeedbackPackage[]> => {
      const response = await api.get<ReceivedFeedbackResponse>('/profile/feedback/received')
      return response.data.packages
    },
  })
}

export function useGivenFeedback() {
  return useQuery({
    queryKey: ['profile', 'feedback', 'given'],
    queryFn: async (): Promise<GivenFeedbackResponse> => {
      const response = await api.get<GivenFeedbackResponse>('/profile/feedback/given')
      return response.data
    },
  })
}
