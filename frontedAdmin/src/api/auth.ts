import request from '../utils/request'
import type { LoginRequest, LoginResponse, RegisterRequest, RegisterResponse, RefreshTokenRequest } from '../types'

export function login(data: LoginRequest): Promise<LoginResponse> {
  return request.post('/auth/login', data).then(res => res.data)
}

export function register(data: RegisterRequest): Promise<RegisterResponse> {
  return request.post('/auth/register', data).then(res => res.data)
}

export function refreshToken(data: RefreshTokenRequest): Promise<LoginResponse> {
  return request.post('/auth/refresh', data).then(res => res.data)
}