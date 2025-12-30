import { useMutation } from '@tanstack/react-query'
import api, { getErrorMessage } from '@/services/api'
import type { CreateReportRequest } from '@/types/api'

interface ReportResponse {
  id: string
  targetType: string
  targetId: string
  reason: string
  status: string
  createdAt: string
}

export function useCreateReport() {
  return useMutation({
    mutationFn: async (data: CreateReportRequest): Promise<ReportResponse> => {
      const response = await api.post<ReportResponse>('/reports', data)
      return response.data
    },
    onError: (error) => {
      console.error('Failed to create report:', getErrorMessage(error))
    },
  })
}
