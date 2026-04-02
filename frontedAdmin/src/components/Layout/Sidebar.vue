<template>
  <div class="sidebar">
    <div class="sidebar-logo">
      <span class="logo-text">推文管理</span>
    </div>
    <el-menu
      :default-active="activeMenu"
      class="sidebar-menu"
      router
      background-color="#f8fafc"
      text-color="#64748b"
      active-text-color="#1a365d"
    >
      <el-menu-item index="/dashboard">
        <el-icon><Odometer /></el-icon>
        <span>仪表板</span>
      </el-menu-item>
      <el-menu-item index="/posts">
        <el-icon><Document /></el-icon>
        <span>文章管理</span>
      </el-menu-item>
      <el-menu-item index="/images/upload">
        <el-icon><Picture /></el-icon>
        <span>图片上传</span>
      </el-menu-item>
    </el-menu>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()

const activeMenu = computed(() => {
  if (route.path.startsWith('/posts')) {
    return '/posts'
  }
  return route.path
})
</script>

<style scoped>
.sidebar {
  width: 220px;
  height: 100%;
  background-color: #f8fafc;
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
}

.sidebar-logo {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-bottom: 1px solid var(--border-color);
}

.logo-text {
  font-size: 18px;
  font-weight: 600;
  color: var(--color-primary);
  letter-spacing: 2px;
}

.sidebar-menu {
  flex: 1;
  border-right: none;
  padding-top: 8px;
}

.sidebar-menu .el-menu-item {
  height: 48px;
  line-height: 48px;
  margin: 4px 8px;
  border-radius: var(--radius-sm);
}

.sidebar-menu .el-menu-item:hover {
  background-color: #e2e8f0 !important;
}

.sidebar-menu .el-menu-item.is-active {
  background-color: #e2e8f0 !important;
  color: var(--color-primary) !important;
  font-weight: 500;
}

.sidebar-menu .el-menu-item .el-icon {
  margin-right: 8px;
}
</style>
