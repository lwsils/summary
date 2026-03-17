import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      redirect: '/exams'
    },
    {
      path: '/exams',
      name: 'exams',
      component: () => import('../views/ExamList.vue')
    },
    {
      path: '/exams/:id/questions',
      name: 'questions',
      component: () => import('../views/QuestionList.vue')
    },
    {
      path: '/questions/:id',
      name: 'question-detail',
      component: () => import('../views/QuestionDetail.vue')
    }
  ]
})

export default router
