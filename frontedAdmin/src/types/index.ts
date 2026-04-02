export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponse {
  token: string
  refresh_token: string
}

export interface RegisterRequest {
  email: string
  password: string
  password_confirm: string
  username: string
}

export interface RegisterResponse {
  id: number
}

export interface RefreshTokenRequest {
  refresh_token: string
}

export interface MessageResponse {
  message: string
}

export interface Post {
  id: number
  title: string
  content: string
  username: string
  like_count: number
  created_at: string
  updated_at: string
}

export interface Comment {
  id: number
  content: string
  username: string
  like_count: number
  created_at: string
  updated_at: string
}

export interface PostDetail extends Post {
  comments: Comment[]
}

export interface GetAllPostsResp {
  data: PostDetail[]
  current_page: number
  total_page: number
  limit: number
}

export interface CreateOrUpdatePostReq {
  title: string
  content: string
}

export interface CreateOrUpdatePostRep {
  id: number
}

export interface StoreCommentReq {
  post_id: number
  content: string
}

export interface LikeOrUnlikePostReq {
  post_id: number
}

export interface CommentLikeOrDislikeReq {
  comment_id: number
}

export interface UploadImageResponse {
  object_key: string
  size: number
}

export interface PaginationParams {
  page: number
  limit: number
}