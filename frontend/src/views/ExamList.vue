<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { examApi, type Exam } from '@/api/exam'

const router = useRouter()
const exams = ref<Exam[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const formData = ref({
  name: '',
  exam_date: '',
  subject: 'math',
  description: ''
})

// 加载考试列表
const loadExams = async () => {
  loading.value = true
  try {
    exams.value = await examApi.list()
  } catch (error) {
    ElMessage.error('加载考试列表失败')
  } finally {
    loading.value = false
  }
}

// 打开新建对话框
const openDialog = () => {
  formData.value = {
    name: '',
    exam_date: '',
    subject: 'math',
    description: ''
  }
  dialogVisible.value = true
}

// 创建考试
const createExam = async () => {
  if (!formData.value.name) {
    ElMessage.warning('请输入考试名称')
    return
  }

  try {
    await examApi.create(formData.value)
    ElMessage.success('创建成功')
    dialogVisible.value = false
    loadExams()
  } catch (error) {
    ElMessage.error('创建失败')
  }
}

// 删除考试
const deleteExam = async (exam: Exam) => {
  try {
    await ElMessageBox.confirm(`确定要删除"${exam.name}"吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await examApi.delete(exam.id)
    ElMessage.success('删除成功')
    loadExams()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 查看错题
const viewQuestions = (exam: Exam) => {
  router.push(`/exams/${exam.id}/questions`)
}

// 格式化日期
const formatDate = (date?: string) => {
  if (!date) return '-'
  return new Date(date).toLocaleDateString('zh-CN')
}

onMounted(() => {
  loadExams()
})
</script>

<template>
  <div class="exam-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>考试列表</span>
          <el-button type="primary" @click="openDialog">
            <el-icon><Plus /></el-icon>
            新建考试
          </el-button>
        </div>
      </template>

      <el-table :data="exams" v-loading="loading" stripe>
        <el-table-column prop="name" label="考试名称" min-width="200" />
        <el-table-column prop="subject" label="科目" width="100">
          <template #default="{ row }">
            {{ row.subject || '数学' }}
          </template>
        </el-table-column>
        <el-table-column prop="exam_date" label="考试日期" width="120">
          <template #default="{ row }">
            {{ formatDate(row.exam_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="viewQuestions(row)">
              查看错题
            </el-button>
            <el-button type="danger" size="small" @click="deleteExam(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && exams.length === 0" description="暂无考试记录" />
    </el-card>

    <!-- 新建考试对话框 -->
    <el-dialog v-model="dialogVisible" title="新建考试" width="500px">
      <el-form :model="formData" label-width="100px">
        <el-form-item label="考试名称" required>
          <el-input v-model="formData.name" placeholder="例如：期中考试" />
        </el-form-item>
        <el-form-item label="考试日期">
          <el-date-picker
            v-model="formData.exam_date"
            type="date"
            placeholder="选择日期"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="科目">
          <el-input v-model="formData.subject" placeholder="例如：数学" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input
            v-model="formData.description"
            type="textarea"
            :rows="3"
            placeholder="考试描述"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="createExam">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.exam-list {
  max-width: 1200px;
  margin: 0 auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
