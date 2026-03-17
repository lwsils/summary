import api from './index'

export interface AISolution {
  id: number
  question_id: number
  solution_text: string
  analysis?: string
  key_points?: string[]
  ai_model?: string
  generation_status: 'pending' | 'generating' | 'completed' | 'failed'
  created_at: string
}

export const aiApi = {
  // 生成AI解答
  generate: (questionId: number) =>
    api.post<any, AISolution>(`/ai/questions/${questionId}/solution`),

  // 获取AI解答
  get: (questionId: number) => api.get<any, AISolution>(`/ai/questions/${questionId}/solution`),

  // 重新生成
  regenerate: (questionId: number) =>
    api.put<any, AISolution>(`/ai/questions/${questionId}/solution/regenerate`),

  // 更新AI解答
  update: (solutionId: number, data: Partial<AISolution>) =>
    api.put<any, AISolution>(`/ai/solutions/${solutionId}`, data)
}
