import request from '../utils/request'
import type {
  GetAllPostsResp,
  PostDetail,
  CreateOrUpdatePostReq,
  CreateOrUpdatePostRep,
  LikeOrUnlikePostReq,
  MessageResponse,
  PaginationParams,
} from '../types'

export function getPosts(params: PaginationParams): Promise<GetAllPostsResp> {
  return request.get('/tweets/', { params }).then(res => res.data)
}

export function getPostDetail(postId: number): Promise<PostDetail> {
  return request.get(`/tweets/${postId}/detail`).then(res => res.data)
}

export function createPost(data: CreateOrUpdatePostReq): Promise<CreateOrUpdatePostRep> {
  return request.post('/tweets/', data).then(res => res.data)
}

export function updatePost(postId: number, data: CreateOrUpdatePostReq): Promise<CreateOrUpdatePostRep> {
  return request.put(`/tweets/${postId}/update`, data).then(res => res.data)
}

export function deletePost(postId: number): Promise<MessageResponse> {
  return request.delete(`/tweets/${postId}/delete`).then(res => res.data)
}

export function likeOrUnlikePost(data: LikeOrUnlikePostReq): Promise<MessageResponse> {
  return request.post('/tweets/action', data).then(res => res.data)
}