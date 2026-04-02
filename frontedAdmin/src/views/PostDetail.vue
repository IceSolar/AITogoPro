<template>
  <div class="post-detail" v-loading="loading">
    <div class="page-header">
      <el-button link @click="$router.back()">
        <el-icon><ArrowLeft /></el-icon>
        返回列表
      </el-button>
    </div>

    <div class="detail-container" v-if="post">
      <div class="detail-header">
        <h1>{{ post.title }}</h1>
        <div class="meta">
          <span>{{ post.username }}</span>
          <span class="divider">·</span>
          <span>{{ formatDate(post.created_at) }}</span>
          <span class="divider">·</span>
          <span>{{ post.like_count }} 点赞</span>
        </div>
      </div>

      <div class="detail-content">
        {{ post.content }}
      </div>

      <div class="detail-actions">
        <el-button @click="handleLike">
          <el-icon><Star /></el-icon>
          点赞
        </el-button>
        <el-button type="primary" @click="$router.push(`/posts/${post.id}/edit`)">
          编辑文章
        </el-button>
      </div>
    </div>

    <div class="comments-section">
      <h3>评论 ({{ post?.comments?.length || 0 }})</h3>
      
      <div class="comment-form">
        <el-input
          v-model="commentForm.content"
          type="textarea"
          :rows="3"
          placeholder="写下你的评论..."
        />
        <el-button 
          type="primary" 
          :loading="commentLoading" 
          @click="handleAddComment"
          style="margin-top: 12px;"
        >
          发表评论
        </el-button>
      </div>

      <div class="comment-list" v-if="post?.comments?.length">
        <div v-for="comment in post.comments" :key="comment.id" class="comment-item">
          <div class="comment-header">
            <span class="comment-author">{{ comment.username }}</span>
            <span class="comment-date">{{ formatDate(comment.created_at) }}</span>
          </div>
          <div class="comment-content">{{ comment.content }}</div>
          <div class="comment-actions">
            <el-button link size="small" @click="handleLikeComment(comment.id)">
              <el-icon><Star /></el-icon>
              {{ comment.like_count }}
            </el-button>
          </div>
        </div>
      </div>
      <div v-else class="empty-comments">
        暂无评论
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getPostDetail, likeOrUnlikePost } from '../api/post'
import { createComment, likeOrUnlikeComment } from '../api/comment'
import { ElMessage } from 'element-plus'
import type { PostDetail } from '../types'

const route = useRoute()
const postId = Number(route.params.id)

const loading = ref(false)
const commentLoading = ref(false)
const post = ref<PostDetail | null>(null)
const commentForm = reactive({
  content: '',
})

const fetchPost = async () => {
  loading.value = true
  try {
    post.value = await getPostDetail(postId)
  } catch (error) {
    ElMessage.error('获取文章失败')
  } finally {
    loading.value = false
  }
}

const handleLike = async () => {
  try {
    await likeOrUnlikePost({ post_id: postId })
    await fetchPost()
  } catch (error) {
    ElMessage.error('点赞失败')
  }
}

const handleLikeComment = async (commentId: number) => {
  try {
    await likeOrUnlikeComment({ comment_id: commentId })
    await fetchPost()
  } catch (error) {
    ElMessage.error('点赞评论失败')
  }
}

const handleAddComment = async () => {
  if (!commentForm.content.trim()) {
    ElMessage.warning('请输入评论内容')
    return
  }
  commentLoading.value = true
  try {
    await createComment({ post_id: postId, content: commentForm.content })
    ElMessage.success('评论成功')
    commentForm.content = ''
    await fetchPost()
  } catch (error) {
    ElMessage.error('评论失败')
  } finally {
    commentLoading.value = false
  }
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString()
}

onMounted(() => {
  fetchPost()
})
</script>

<style scoped>
.post-detail {
  padding: 0;
  max-width: 800px;
}

.page-header {
  margin-bottom: 24px;
}

.page-header .el-button {
  color: var(--text-secondary);
}

.page-header .el-button:hover {
  color: var(--color-primary);
}

.detail-container {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  padding: 32px;
  margin-bottom: 24px;
}

.detail-header {
  margin-bottom: 24px;
  padding-bottom: 24px;
  border-bottom: 1px solid var(--border-color);
}

.detail-header h1 {
  font-size: 24px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 12px;
  line-height: 1.4;
}

.meta {
  font-size: 14px;
  color: var(--text-secondary);
}

.meta .divider {
  margin: 0 8px;
}

.detail-content {
  font-size: 15px;
  line-height: 1.8;
  color: var(--text-primary);
  white-space: pre-wrap;
  margin-bottom: 24px;
}

.detail-actions {
  display: flex;
  gap: 12px;
  padding-top: 24px;
  border-top: 1px solid var(--border-color);
}

.comments-section {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  padding: 24px;
}

.comments-section h3 {
  font-size: 16px;
  font-weight: 500;
  color: var(--text-primary);
  margin-bottom: 20px;
}

.comment-form {
  margin-bottom: 24px;
  padding-bottom: 24px;
  border-bottom: 1px solid var(--border-color);
}

.comment-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.comment-item {
  padding: 16px 0;
  border-bottom: 1px solid var(--border-color);
}

.comment-item:last-child {
  border-bottom: none;
}

.comment-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.comment-author {
  font-weight: 500;
  color: var(--text-primary);
  font-size: 14px;
}

.comment-date {
  font-size: 12px;
  color: var(--text-muted);
}

.comment-content {
  font-size: 14px;
  color: var(--text-primary);
  line-height: 1.6;
  margin-bottom: 8px;
}

.comment-actions {
  display: flex;
  justify-content: flex-end;
}

.empty-comments {
  text-align: center;
  padding: 40px 0;
  color: var(--text-muted);
  font-size: 14px;
}
</style>
