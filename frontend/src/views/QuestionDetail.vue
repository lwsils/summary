<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { questionApi, type WrongQuestion } from '@/api/question'
import { categoryApi, type ErrorCategory, type ErrorAnalysis } from '@/api/category'
import { aiApi, type AISolution } from '@/api/ai'

const route = useRoute()
const router = useRouter()
const questionId = computed(() => Number(route.params.id))

const question = ref<WrongQuestion | null>(null)
const categories = ref<ErrorCategory[]>([])
const analyses = ref<ErrorAnalysis[]>([])
const aiSolution = ref<AISolution | null>(null)
const loading = ref(false)

// 错误分析对话框
const analysisDialogVisible = ref(false)
const analysisForm = ref({
  category_id: null as number | null,
  notes: ''
})

// 加载错题详情
const loadQuestion = async () => {
  loading.value = true
  try {
    question.value = await questionApi.get(questionId.value)
  } catch (error) {
    ElMessage.error('加载错题详情失败')
  } finally {
    loading.value = false
  }
}

// 加载错误分类
const loadCategories = async () => {
  try {
    categories.value = await categoryApi.list()
    // 如果没有分类，初始化默认分类
    if (categories.value.length === 0) {
      await categoryApi.initDefault()
      categories.value = await categoryApi.list()
    }
  } catch (error) {
    console.error('加载分类失败', error)
  }
}

// 加载错误分析
const loadAnalyses = async () => {
  try {
    analyses.value = await categoryApi.getAnalysis(questionId.value)
  } catch (error) {
    console.error('加载错误分析失败', error)
  }
}

// 加载AI解答
const loadAISolution = async () => {
  try {
    aiSolution.value = await aiApi.get(questionId.value)
  } catch (error) {
    // AI解答可能不存在，不显示错误
    aiSolution.value = null
  }
}

// 添加错误分析
const addAnalysis = async () => {
  if (!analysisForm.value.category_id) {
    ElMessage.warning('请选择错误分类')
    return
  }

  try {
    await categoryApi.addAnalysis({
      question_id: questionId.value,
      category_id: analysisForm.value.category_id,
      notes: analysisForm.value.notes
    })
    ElMessage.success('添加成功')
    analysisDialogVisible.value = false
    analysisForm.value = { category_id: null, notes: '' }
    loadAnalyses()
  } catch (error) {
    ElMessage.error('添加失败')
  }
}

// 生成AI解答
const generateAISolution = async () => {
  try {
    await aiApi.generate(questionId.value)
    ElMessage.success('AI解答生成中，请稍后刷新查看')
    setTimeout(() => {
      loadAISolution()
    }, 2000)
  } catch (error: any) {
    ElMessage.error(error.message || '生成失败')
  }
}

// 重新生成AI解答
const regenerateAISolution = async () => {
  try {
    await aiApi.regenerate(questionId.value)
    ElMessage.success('正在重新生成，请稍后刷新查看')
    setTimeout(() => {
      loadAISolution()
    }, 2000)
  } catch (error) {
    ElMessage.error('重新生成失败')
  }
}

// 返回
const goBack = () => {
  if (question.value?.exam_id) {
    router.push(`/exams/${question.value.exam_id}/questions`)
  } else {
    router.push('/exams')
  }
}

// 格式化日期
const formatDate = (date: string) => {
  return new Date(date).toLocaleString('zh-CN')
}

onMounted(() => {
  loadQuestion()
  loadCategories()
  loadAnalyses()
  loadAISolution()
})
</script>

<template>
  <div class="question-detail">
    <el-card class="header-card">
      <el-button @click="goBack">
        <el-icon><ArrowLeft /></el-icon>
        返回
      </el-button>
    </el-card>

    <el-row :gutter="20" style="margin-top: 20px">
      <!-- 左侧：题目信息 -->
      <el-col :span="12">
        <el-card v-loading="loading">
          <template #header>
            <span>题目信息</span>
          </template>

          <div v-if="question">
            <div class="info-item">
              <label>原始图片：</label>
              <el-image
                :src="`http://localhost:8080/${question.original_image_path}`"
                fit="contain"
                style="width: 100%; max-height: 500px"
                :preview-src-list="[`http://localhost:8080/${question.original_image_path}`]"
              />
            </div>

            <el-divider />

            <div class="info-item">
              <label>OCR识别状态：</label>
              <el-tag :type="question.ocr_status === 'completed' ? 'success' : 'info'">
                {{ question.ocr_status }}
              </el-tag>
            </div>

            <div class="info-item" v-if="question.ocr_text">
              <label>OCR识别文本：</label>
              <div class="ocr-text">{{ question.ocr_text }}</div>
            </div>

            <div class="info-item" v-if="question.my_answer">
              <label>我的答案：</label>
              <div>{{ question.my_answer }}</div>
            </div>

            <div class="info-item" v-if="question.correct_answer">
              <label>正确答案：</label>
              <div>{{ question.correct_answer }}</div>
            </div>

            <div class="info-item">
              <label>难度：</label>
              <el-tag v-if="question.difficulty">{{ question.difficulty }}</el-tag>
              <span v-else>-</span>
            </div>

            <div class="info-item">
              <label>上传时间：</label>
              <span>{{ formatDate(question.created_at) }}</span>
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 右侧：错误分析和AI解答 -->
      <el-col :span="12">
        <!-- 错误分析 -->
        <el-card>
          <template #header>
            <div class="card-header">
              <span>错误分析</span>
              <el-button type="primary" size="small" @click="analysisDialogVisible = true">
                添加分析
              </el-button>
            </div>
          </template>

          <div v-if="analyses.length > 0">
            <div v-for="item in analyses" :key="item.id" class="analysis-item">
              <el-tag type="warning">{{ item.category?.name }}</el-tag>
              <div v-if="item.notes" style="margin-top: 8px">{{ item.notes }}</div>
            </div>
          </div>
          <el-empty v-else description="暂无错误分析" :image-size="80" />
        </el-card>

        <!-- AI解答 -->
        <el-card style="margin-top: 20px">
          <template #header>
            <div class="card-header">
              <span>AI解答</span>
              <div>
                <el-button
                  v-if="!aiSolution"
                  type="primary"
                  size="small"
                  @click="generateAISolution"
                >
                  生成解答
                </el-button>
                <el-button
                  v-else
                  type="warning"
                  size="small"
                  @click="regenerateAISolution"
                >
                  重新生成
                </el-button>
              </div>
            </div>
          </template>

          <div v-if="aiSolution">
            <div v-if="aiSolution.generation_status === 'completed'">
              <div class="ai-section">
                <h4>题目分析</h4>
                <p>{{ aiSolution.analysis || '暂无分析' }}</p>
              </div>

              <div class="ai-section">
                <h4>解答步骤</h4>
                <p style="white-space: pre-wrap">{{ aiSolution.solution_text }}</p>
              </div>

              <div class="ai-section" v-if="aiSolution.key_points && aiSolution.key_points.length">
                <h4>关键知识点</h4>
                <el-tag
                  v-for="(point, idx) in aiSolution.key_points"
                  :key="idx"
                  style="margin-right: 8px"
                >
                  {{ point }}
                </el-tag>
              </div>
            </div>
            <div v-else>
              <el-alert
                :title="`状态: ${aiSolution.generation_status}`"
                type="info"
                :closable="false"
              />
            </div>
          </div>
          <el-empty v-else description="暂无AI解答，点击生成" :image-size="80" />
        </el-card>
      </el-col>
    </el-row>

    <!-- 添加错误分析对话框 -->
    <el-dialog v-model="analysisDialogVisible" title="添加错误分析" width="500px">
      <el-form :model="analysisForm" label-width="100px">
        <el-form-item label="错误类型" required>
          <el-select v-model="analysisForm.category_id" placeholder="请选择错误类型">
            <el-option
              v-for="cat in categories"
              :key="cat.id"
              :label="cat.name"
              :value="cat.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input
            v-model="analysisForm.notes"
            type="textarea"
            :rows="3"
            placeholder="补充说明"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="analysisDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="addAnalysis">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.question-detail {
  max-width: 1400px;
  margin: 0 auto;
}

.header-card {
  margin-bottom: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.info-item {
  margin-bottom: 16px;
}

.info-item label {
  font-weight: 500;
  color: #606266;
  display: block;
  margin-bottom: 8px;
}

.ocr-text {
  background-color: #f5f7fa;
  padding: 12px;
  border-radius: 4px;
  white-space: pre-wrap;
}

.analysis-item {
  padding: 12px;
  background-color: #f5f7fa;
  border-radius: 4px;
  margin-bottom: 12px;
}

.ai-section {
  margin-bottom: 24px;
}

.ai-section h4 {
  margin: 0 0 12px 0;
  color: #303133;
}

.ai-section p {
  margin: 0;
  color: #606266;
  line-height: 1.6;
}
</style>
