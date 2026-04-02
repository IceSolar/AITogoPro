<template>
  <div class="post-edit">
    <div class="page-header">
      <h2>编辑文章</h2>
      <p class="subtitle">修改文章内容</p>
    </div>

    <div class="form-container" v-loading="pageLoading">
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        @submit.prevent="handleSubmit"
      >
        <el-form-item label="标题" prop="title">
          <el-input v-model="form.title" placeholder="请输入文章标题" size="large" />
        </el-form-item>
        <el-form-item label="内容" prop="content">
          <el-input
            v-model="form.content"
            type="textarea"
            :rows="12"
            placeholder="请输入文章内容"
          />
        </el-form-item>
        <el-form-item>
          <div class="form-actions">
            <el-button @click="$router.back()">取消</el-button>
            <el-button type="primary" :loading="loading" native-type="submit">
              保存修改
            </el-button>
          </div>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { getPostDetail, updatePost } from '../api/post'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import type { CreateOrUpdatePostReq } from '../types'

const router = useRouter()
const route = useRoute()
const formRef = ref<FormInstance>()
const loading = ref(false)
const pageLoading = ref(false)

const postId = Number(route.params.id)

const form = reactive<CreateOrUpdatePostReq>({
  title: '',
  content: '',
})

const rules: FormRules = {
  title: [
    { required: true, message: '请输入标题', trigger: 'blur' },
  ],
  content: [
    { required: true, message: '请输入内容', trigger: 'blur' },
  ],
}

const fetchPost = async () => {
  pageLoading.value = true
  try {
    const res = await getPostDetail(postId)
    form.title = res.title
    form.content = res.content
  } catch (error) {
    ElMessage.error('获取文章失败')
    router.push('/posts')
  } finally {
    pageLoading.value = false
  }
}

const handleSubmit = async () => {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    loading.value = true
    try {
      await updatePost(postId, form)
      ElMessage.success('文章更新成功')
      router.push('/posts')
    } catch (error) {
      ElMessage.error('更新文章失败')
    } finally {
      loading.value = false
    }
  })
}

onMounted(() => {
  fetchPost()
})
</script>

<style scoped>
.post-edit {
  padding: 0;
  max-width: 800px;
}

.page-header {
  margin-bottom: 24px;
}

.page-header h2 {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.subtitle {
  font-size: 14px;
  color: var(--text-secondary);
}

.form-container {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  padding: 32px;
}

.form-container :deep(.el-form-item__label) {
  font-weight: 500;
  color: var(--text-primary);
}

.form-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
  width: 100%;
  padding-top: 16px;
  border-top: 1px solid var(--border-color);
}
</style>
