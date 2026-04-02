import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { requiresAuth: false },
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('../views/Register.vue'),
    meta: { requiresAuth: false },
  },
  {
    path: '/',
    component: () => import('../components/Layout/index.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('../views/Dashboard.vue'),
        meta: { requiresAuth: true, title: '仪表板' },
      },
      {
        path: 'posts',
        name: 'PostList',
        component: () => import('../views/PostList.vue'),
        meta: { requiresAuth: true, title: '文章管理' },
      },
      {
        path: 'posts/create',
        name: 'PostCreate',
        component: () => import('../views/PostCreate.vue'),
        meta: { requiresAuth: true, title: '创建文章' },
      },
      {
        path: 'posts/:id',
        name: 'PostDetail',
        component: () => import('../views/PostDetail.vue'),
        meta: { requiresAuth: true, title: '文章详情' },
      },
      {
        path: 'posts/:id/edit',
        name: 'PostEdit',
        component: () => import('../views/PostEdit.vue'),
        meta: { requiresAuth: true, title: '编辑文章' },
      },
      {
        path: 'images/upload',
        name: 'ImageUpload',
        component: () => import('../views/ImageUpload.vue'),
        meta: { requiresAuth: true, title: '图片上传' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('../views/NotFound.vue'),
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, _from, next) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth && !authStore.isLoggedIn()) {
    next({ name: 'Login' })
  } else if (!to.meta.requiresAuth && authStore.isLoggedIn() && (to.name === 'Login' || to.name === 'Register')) {
    next({ name: 'Dashboard' })
  } else {
    next()
  }
})

export default router