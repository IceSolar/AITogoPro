import request from '../utils/request'
import type { UploadImageResponse } from '../types'

export function uploadImage(file: File): Promise<UploadImageResponse> {
  const formData = new FormData()
  formData.append('file', file)
  return request.post('/images/upload', formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  }).then(res => res.data)
}

export function getImageUrl(key: string): string {
  return `http://localhost:8080/images/${key}`
}