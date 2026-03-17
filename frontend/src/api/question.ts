import api from './index'
import type { Exam } from './exam'

export interface WrongQuestion {
  id: number
  exam_id: number
  original_image_path: string
  ocr_text?: string
  ocr_images?: string[]
  ocr_status: 'pending' | 'processing' | 'completed' | 'failed'
  ocr_error?: string
  my_answer?: string
  correct_answer?: string
  difficulty?: 'easy' | 'medium' | 'hard'
  created_at: string
  updated_at: string
  exam?: Exam
  error_analysis?: any[]
  ai_solution?: any
}

export const questionApi = {
  // 获取错题列表
  list: (examId?: number) => {
    const params = examId ? { exam_id: examId } : {}
    return api.get<any, WrongQuestion[]>('/questions', { params })
  },

  // 获取错题详情
  get: (id: number) => api.get<any, WrongQuestion>(`/questions/${id}`),

  // 创建错题（上传图片）
  create: (examId: number, file: File) => {
    const formData = new FormData()
    formData.append('exam_id', String(examId))
    formData.append('image', file)
    return api.post<any, WrongQuestion>('/questions', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
  },

  // 更新错题
  update: (id: number, data: Partial<WrongQuestion>) =>
    api.put<any, WrongQuestion>(`/questions/${id}`, data),

  // 删除错题
  delete: (id: number) => api.delete(`/questions/${id}`)
}
