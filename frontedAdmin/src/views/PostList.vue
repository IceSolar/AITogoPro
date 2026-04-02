<template>
  <div class="post-list">
    <div class="page-header">
      <div class="header-left">
        <h2>文章管理</h2>
        <p class="subtitle">管理所有文章内容</p>
      </div>
      <el-button type="primary" @click="$router.push('/posts/create')">
        <el-icon><Plus /></el-icon>
        创建文章
      </el-button>
    </div>

    <div class="table-container">
      <el-table :data="posts" v-loading="loading" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="title" label="标题" min-width="200" />
        <el-table-column prop="username" label="作者" width="120" />
        <el-table-column prop="like_count" label="点赞" width="80" align="center" />
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/posts/${row.id}`)">
              查看
            </el-button>
            <el-button link type="primary" @click="$router.push(`/posts/${row.id}/edit`)">
              编辑
            </el-button>
            <el-popconfirm
              title="确定要删除这篇文章吗？"
              @confirm="handleDelete(row.id)"
            >
              <template #reference>
                <el-button link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.limit"
          :page-sizes="[10, 20, 50]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { getPosts, deletePost } from '../api/post'
import { ElMessage } from 'element-plus'
import type { PostDetail } from '../types'

const loading = ref(false)
const posts = ref<PostDetail[]>([])
const pagination = reactive({
  page: 1,
  limit: 10,
  total: 0,
})

const fetchPosts = async () => {
  loading.value = true
  try {
    const res = await getPosts({ page: pagination.page, limit: pagination.limit })
    posts.value = res.data || []
    pagination.total = res.total_page * pagination.limit
  } catch (error) {
    ElMessage.error('获取文章列表失败')
  } finally {
    loading.value = false
  }
}

const handleDelete = async (id: number) => {
  try {
    await deletePost(id)
    ElMessage.success('文章删除成功')
    fetchPosts()
  } catch (error) {
    ElMessage.error('删除文章失败')
  }
}

const handleSizeChange = (val: number) => {
  pagination.limit = val
  pagination.page = 1
  fetchPosts()
}

const handlePageChange = (val: number) => {
  pagination.page = val
  fetchPosts()
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString()
}

onMounted(() => {
  fetchPosts()
})
</script>

<style scoped>
.post-list {
  padding: 0;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
}

.header-left h2 {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.subtitle {
  font-size: 14px;
  color: var(--text-secondary);
}

.table-container {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  overflow: hidden;
}

.table-container :deep(.el-table) {
  --el-table-header-bg-color: var(--bg-primary);
  --el-table-row-hover-bg-color: var(--bg-secondary);
}

.table-container :deep(.el-table th.el-table__cell) {
  font-weight: 500;
  color: var(--text-secondary);
  font-size: 13px;
  border-bottom: 1px solid var(--border-color);
}

.table-container :deep(.el-table td.el-table__cell) {
  border-bottom: 1px solid var(--border-color);
}

.table-container :deep(.el-table tr:last-child td) {
  border-bottom: none;
}

.pagination {
  padding: 16px 24px;
  display: flex;
  justify-content: flex-end;
  border-top: 1px solid var(--border-color);
}
</style>
