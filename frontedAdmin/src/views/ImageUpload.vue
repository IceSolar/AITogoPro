<template>
  <div class="image-upload">
    <div class="page-header">
      <h2>图片上传</h2>
      <p class="subtitle">上传并管理图片资源</p>
    </div>

    <div class="upload-container">
      <el-upload
        class="upload-area"
        drag
        :auto-upload="false"
        :on-change="handleFileChange"
        :file-list="fileList"
        accept="image/jpeg,image/png,image/gif,image/webp"
        :limit="1"
      >
        <div class="upload-inner">
          <el-icon :size="48" class="upload-icon"><Upload /></el-icon>
          <div class="upload-text">
            拖拽文件到此处，或 <em>点击上传</em>
          </div>
          <div class="upload-hint">
            支持 JPEG、PNG、GIF、WebP 格式，最大 10MB
          </div>
        </div>
      </el-upload>

      <div class="upload-actions">
        <el-button
          type="primary"
          :loading="uploading"
          :disabled="!selectedFile"
          size="large"
          @click="handleUpload"
        >
          开始上传
        </el-button>
      </div>
    </div>

    <div class="result-container" v-if="uploadedImage">
      <h3>上传成功</h3>
      <div class="result-content">
        <div class="result-info">
          <div class="info-item">
            <span class="info-label">对象键</span>
            <span class="info-value">{{ uploadedImage.object_key }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">文件大小</span>
            <span class="info-value">{{ formatSize(uploadedImage.size) }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">图片链接</span>
            <div class="url-row">
              <el-link :href="imageUrl" target="_blank" type="primary">
                {{ imageUrl }}
              </el-link>
              <el-button size="small" @click="copyUrl">复制</el-button>
            </div>
          </div>
        </div>
        <div class="result-preview">
          <el-image
            :src="imageUrl"
            fit="contain"
            style="max-width: 300px; max-height: 200px;"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { uploadImage, getImageUrl } from '../api/image'
import { ElMessage, type UploadFile } from 'element-plus'
import type { UploadImageResponse } from '../types'

const selectedFile = ref<File | null>(null)
const fileList = ref<UploadFile[]>([])
const uploading = ref(false)
const uploadedImage = ref<UploadImageResponse | null>(null)

const imageUrl = ref('')

const handleFileChange = (file: UploadFile) => {
  selectedFile.value = file.raw || null
}

const handleUpload = async () => {
  if (!selectedFile.value) {
    ElMessage.warning('请先选择文件')
    return
  }

  uploading.value = true
  try {
    const res = await uploadImage(selectedFile.value)
    uploadedImage.value = res
    imageUrl.value = getImageUrl(res.object_key)
    ElMessage.success('图片上传成功')
    selectedFile.value = null
    fileList.value = []
  } catch (error) {
    ElMessage.error('图片上传失败')
  } finally {
    uploading.value = false
  }
}

const formatSize = (bytes: number) => {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(2) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(2) + ' MB'
}

const copyUrl = async () => {
  try {
    await navigator.clipboard.writeText(imageUrl.value)
    ElMessage.success('链接已复制')
  } catch {
    ElMessage.error('复制失败')
  }
}
</script>

<style scoped>
.image-upload {
  padding: 0;
  max-width: 600px;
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

.upload-container {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  padding: 32px;
  margin-bottom: 24px;
}

.upload-area :deep(.el-upload) {
  width: 100%;
}

.upload-area :deep(.el-upload-dragger) {
  width: 100%;
  padding: 48px;
  border: 2px dashed var(--border-color);
  border-radius: var(--radius-md);
  background-color: var(--bg-secondary);
}

.upload-area :deep(.el-upload-dragger:hover) {
  border-color: var(--color-primary-light);
}

.upload-inner {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.upload-icon {
  color: var(--text-muted);
  margin-bottom: 16px;
}

.upload-text {
  font-size: 15px;
  color: var(--text-secondary);
  margin-bottom: 8px;
}

.upload-text em {
  color: var(--color-primary-light);
  font-style: normal;
}

.upload-hint {
  font-size: 13px;
  color: var(--text-muted);
}

.upload-actions {
  margin-top: 24px;
  display: flex;
  justify-content: center;
}

.result-container {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  padding: 24px;
}

.result-container h3 {
  font-size: 16px;
  font-weight: 500;
  color: var(--text-primary);
  margin-bottom: 20px;
}

.result-content {
  display: flex;
  gap: 24px;
}

.result-info {
  flex: 1;
}

.info-item {
  margin-bottom: 16px;
}

.info-item:last-child {
  margin-bottom: 0;
}

.info-label {
  display: block;
  font-size: 13px;
  color: var(--text-secondary);
  margin-bottom: 4px;
}

.info-value {
  font-size: 14px;
  color: var(--text-primary);
}

.url-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.result-preview {
  flex-shrink: 0;
  width: 300px;
  height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-secondary);
  border-radius: var(--radius-sm);
  overflow: hidden;
}
</style>
