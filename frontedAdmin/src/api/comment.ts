import request from '../utils/request'
import type { StoreCommentReq, CommentLikeOrDislikeReq, MessageResponse } from '../types'

export function createComment(data: StoreCommentReq): Promise<MessageResponse> {
  return request.post('/comment/', data).then(res => res.data)
}

export function likeOrUnlikeComment(data: CommentLikeOrDislikeReq): Promise<MessageResponse> {
  return request.post('/comment/action', data).then(res => res.data)
}