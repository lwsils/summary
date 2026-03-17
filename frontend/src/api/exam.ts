import api from './index'

export interface Exam {
  id: number
  name: string
  exam_date?: string
  subject?: string
  description?: string
  created_at: string
  updated_at: string
}

export const examApi = {
  // 获取考试列表
  list: () => api.get<any, Exam[]>('/exams'),

  // 获取考试详情
  get: (id: number) => api.get<any, Exam>(`/exams/${id}`),

  // 创建考试
  create: (data: Partial<Exam>) => api.post<any, Exam>('/exams', data),

  // 更新考试
  update: (id: number, data: Partial<Exam>) => api.put<any, Exam>(`/exams/${id}`, data),

  // 删除考试
  delete: (id: number) => api.delete(`/exams/${id}`)
}
