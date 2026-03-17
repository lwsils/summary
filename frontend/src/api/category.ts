import api from './index'

export interface ErrorCategory {
  id: number
  name: string
  parent_id?: number
  description?: string
  created_at: string
}

export interface ErrorAnalysis {
  id: number
  question_id: number
  category_id: number
  notes?: string
  created_at: string
  category?: ErrorCategory
}

export const categoryApi = {
  // 获取分类列表
  list: () => api.get<any, ErrorCategory[]>('/categories'),

  // 创建分类
  create: (data: Partial<ErrorCategory>) =>
    api.post<any, ErrorCategory>('/categories', data),

  // 初始化默认分类
  initDefault: () => api.post('/categories/init'),

  // 添加错误分析
  addAnalysis: (data: { question_id: number; category_id: number; notes?: string }) =>
    api.post<any, ErrorAnalysis>('/categories/analysis', data),

  // 获取错题的错误分析
  getAnalysis: (questionId: number) =>
    api.get<any, ErrorAnalysis[]>(`/categories/analysis/${questionId}`)
}
