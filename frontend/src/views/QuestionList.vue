<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { examApi, type Exam } from '@/api/exam'
import { questionApi, type WrongQuestion } from '@/api/question'

const route = useRoute()
const router = useRouter()
const examId = computed(() => Number(route.params.id))

const exam = ref<Exam | null>(null)
const questions = ref<WrongQuestion[]>([])
const loading = ref(false)
const uploadDialogVisible = ref(false)
const uploadFile = ref<File | null>(null)
const uploading = ref(false)

// 加载考试信息
const loadExam = async () => {
  try {
    exam.value = await examApi.get(examId.value)
  } catch (error) {
    ElMessage.error('加载考试信息失败')
  }
}

// 加载错题列表
const loadQuestions = async () => {
  loading.value = true
  try {
    questions.value = await questionApi.list(examId.value)
  } catch (error) {
    ElMessage.error('加载错题列表失败')
  } finally {
    loading.value = false
  }
}

// 文件选择
const handleFileChange = (file: any) => {
  uploadFile.value = file.raw
  return false // 阻止自动上传
}

// 上传错题
const uploadQuestion = async () => {
  if (!uploadFile.value) {
    ElMessage.warning('请选择图片')
    return
  }

  uploading.value = true
  try {
    await questionApi.create(examId.value, uploadFile.value)
    ElMessage.success('上传成功')
    uploadDialogVisible.value = false
    uploadFile.value = null
    loadQuestions()
  } catch (error) {
    ElMessage.error('上传失败')
  } finally {
    uploading.value = false
  }
}

// 查看错题详情
const viewDetail = (question: WrongQuestion) => {
  router.push(`/questions/${question.id}`)
}

// 删除错题
const deleteQuestion = async (question: WrongQuestion) => {
  try {
    await ElMessageBox.confirm('确定要删除这道错题吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await questionApi.delete(question.id)
    ElMessage.success('删除成功')
    loadQuestions()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 返回考试列表
const goBack = () => {
  router.push('/exams')
}

// OCR状态标签
const getStatusTag = (status: string) => {
  const map: any = {
    pending: { type: 'info', text: '待处理' },
    processing: { type: 'warning', text: '处理中' },
    completed: { type: 'success', text: '已完成' },
    failed: { type: 'danger', text: '失败' }
  }
  return map[status] || { type: 'info', text: status }
}

// 难度标签
const getDifficultyTag = (difficulty?: string) => {
  const map: any = {
    easy: { type: 'success', text: '简单' },
    medium: { type: 'warning', text: '中等' },
    hard: { type: 'danger', text: '困难' }
  }
  return map[difficulty || ''] || { type: 'info', text: '-' }
}

// 格式化日期
const formatDate = (date: string) => {
  return new Date(date).toLocaleString('zh-CN')
}

onMounted(() => {
  loadExam()
  loadQuestions()
})
</script>

<template>
  <div class="question-list">
    <el-card class="header-card">
      <div class="page-header">
        <div>
          <el-button @click="goBack" style="margin-right: 10px">
            <el-icon><ArrowLeft /></el-icon>
            返回
          </el-button>
          <span class="exam-title">{{ exam?.name || '加载中...' }}</span>
        </div>
        <el-button type="primary" @click="uploadDialogVisible = true">
          <el-icon><Upload /></el-icon>
          上传错题
        </el-button>
      </div>
    </el-card>

    <el-card style="margin-top: 20px">
      <el-table :data="questions" v-loading="loading" stripe>
        <el-table-column label="题目预览" width="150">
          <template #default="{ row }">
            <el-image
              :src="`http://localhost:8080/${row.original_image_path}`"
              fit="cover"
              style="width: 120px; height: 80px; cursor: pointer"
              :preview-src-list="[`http://localhost:8080/${row.original_image_path}`]"
            />
          </template>
        </el-table-column>
        <el-table-column label="OCR状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusTag(row.ocr_status).type">
              {{ getStatusTag(row.ocr_status).text }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="ocr_text" label="OCR文本" min-width="250" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.ocr_text || '未识别' }}
          </template>
        </el-table-column>
        <el-table-column label="难度" width="100">
          <template #default="{ row }">
            <el-tag :type="getDifficultyTag(row.difficulty).type">
              {{ getDifficultyTag(row.difficulty).text }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="上传时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="viewDetail(row)">
              详情
            </el-button>
            <el-button type="danger" size="small" @click="deleteQuestion(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && questions.length === 0" description="暂无错题，点击上传添加" />
    </el-card>

    <!-- 上传对话框 -->
    <el-dialog v-model="uploadDialogVisible" title="上传错题" width="500px">
      <el-upload
        drag
        :auto-upload="false"
        :on-change="handleFileChange"
        :limit="1"
        accept="image/*"
      >
        <el-icon class="el-icon--upload"><upload-filled /></el-icon>
        <div class="el-upload__text">
          将图片拖到此处，或<em>点击上传</em>
        </div>
        <template #tip>
          <div class="el-upload__tip">支持jpg/png格式，单个文件不超过10MB</div>
        </template>
      </el-upload>
      <template #footer>
        <el-button @click="uploadDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="uploadQuestion" :loading="uploading">
          上传
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.question-list {
  max-width: 1400px;
  margin: 0 auto;
}

.header-card {
  margin-bottom: 0;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.exam-title {
  font-size: 18px;
  font-weight: 500;
}
</style>
