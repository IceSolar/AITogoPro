import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login as loginApi, register as registerApi, refreshToken as refreshTokenApi } from '../api/auth'
import type { LoginRequest, RegisterRequest } from '../types'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const refreshToken = ref<string>(localStorage.getItem('refresh_token') || '')

  const login = async (data: LoginRequest) => {
    const res = await loginApi(data)
    token.value = res.token
    refreshToken.value = res.refresh_token
    localStorage.setItem('token', res.token)
    localStorage.setItem('refresh_token', res.refresh_token)
  }

  const register = async (data: RegisterRequest) => {
    const res = await registerApi(data)
    return res
  }

  const refreshAccessToken = async () => {
    if (!refreshToken.value) throw new Error('No refresh token')
    const res = await refreshTokenApi({ refresh_token: refreshToken.value })
    token.value = res.token
    refreshToken.value = res.refresh_token
    localStorage.setItem('token', res.token)
    localStorage.setItem('refresh_token', res.refresh_token)
  }

  const logout = () => {
    token.value = ''
    refreshToken.value = ''
    localStorage.removeItem('token')
    localStorage.removeItem('refresh_token')
  }

  const isLoggedIn = () => {
    return !!token.value
  }

  return {
    token,
    refreshToken,
    login,
    register,
    refreshAccessToken,
    logout,
    isLoggedIn,
  }
})