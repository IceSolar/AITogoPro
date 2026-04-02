<template>
  <div class="dashboard">
    <div class="page-header">
      <h2>概览</h2>
      <p class="subtitle">欢迎回来，管理员</p>
    </div>

    <div class="stat-cards">
      <div class="stat-card">
        <div class="stat-bar posts"></div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.totalPosts }}</div>
          <div class="stat-label">文章总数</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-bar comments"></div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.totalComments }}</div>
          <div class="stat-label">评论总数</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-bar users"></div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.totalUsers }}</div>
          <div class="stat-label">用户总数</div>
        </div>
      </div>
    </div>

    <div class="quick-section">
      <h3>快速操作</h3>
      <div class="quick-actions">
        <div class="quick-item" @click="$router.push('/posts/create')">
          <el-icon :size="24"><Plus /></el-icon>
          <span>创建文章</span>
        </div>
        <div class="quick-item" @click="$router.push('/posts')">
          <el-icon :size="24"><List /></el-icon>
          <span>文章列表</span>
        </div>
        <div class="quick-item" @click="$router.push('/images/upload')">
          <el-icon :size="24"><Upload /></el-icon>
          <span>上传图片</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'

const stats = reactive({
  totalPosts: 128,
  totalComments: 356,
  totalUsers: 42,
})
</script>

<style scoped>
.dashboard {
  padding: 0;
}

.page-header {
  margin-bottom: 32px;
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

.stat-cards {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
  margin-bottom: 40px;
}

.stat-card {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  display: flex;
  overflow: hidden;
  transition: box-shadow 0.2s;
}

.stat-card:hover {
  box-shadow: var(--shadow-md);
}

.stat-bar {
  width: 4px;
  flex-shrink: 0;
}

.stat-bar.posts {
  background-color: var(--color-primary);
}

.stat-bar.comments {
  background-color: #38a169;
}

.stat-bar.users {
  background-color: #d69e2e;
}

.stat-content {
  padding: 24px;
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: var(--text-secondary);
}

.quick-section {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  padding: 24px;
}

.quick-section h3 {
  font-size: 16px;
  font-weight: 500;
  color: var(--text-primary);
  margin-bottom: 20px;
}

.quick-actions {
  display: flex;
  gap: 16px;
}

.quick-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 120px;
  height: 80px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all 0.2s;
  color: var(--text-secondary);
  gap: 8px;
}

.quick-item:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
  background-color: #f0f4f8;
}

.quick-item span {
  font-size: 13px;
}
</style>
