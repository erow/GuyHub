import request from '../utils/request'

export interface Repository {
  id: number
  user_id: number
  name: string
  description: string
  is_public: boolean
  star_count: number
  fork_count: number
  created_at: string
  updated_at: string
  user: {
    id: number
    username: string
    nickname: string
    avatar: string
  }
}

export interface RepositoryMember {
  id: number
  user_id: number
  repo_id: number
  role: 'owner' | 'maintainer' | 'contributor' | 'reader'
  user: {
    id: number
    username: string
    nickname: string
    avatar: string
  }
  created_at: string
}

export interface CreateRepositoryParams {
  name: string
  description?: string
  is_public?: boolean
}

export interface UpdateRepositoryParams {
  name?: string
  description?: string
  is_public?: boolean
}

export interface RepositoryListResponse {
  list: Repository[]
  total: number
  page: number
  page_size: number
}

export interface ToggleStarResponse {
  is_starred: boolean
  star_count: number
}

// 创建仓库
export const createRepository = (params: CreateRepositoryParams) => {
  return request.post('/repo', params)
}

// 获取仓库列表
export const getRepositoryList = (params: { page?: number; page_size?: number; type?: 'personal' | 'public' }) => {
  return request.get<RepositoryListResponse>('/repo', { params })
}

// 获取用户星标仓库列表
export const getStarredRepositories = (params: { page?: number; page_size?: number }) => {
  return request.get<RepositoryListResponse>('/repo/starred', { params })
}

// 获取仓库详情
export const getRepositoryDetail = (id: number) => {
  return request.get<{ repository: Repository; members: RepositoryMember[] }>(`/repo/${id}`)
}

// 更新仓库
export const updateRepository = (id: number, params: UpdateRepositoryParams) => {
  return request.put(`/repo/${id}`, params)
}

// 删除仓库
export const deleteRepository = (id: number) => {
  return request.delete(`/repo/${id}`)
}

// 星标/取消星标仓库
export const toggleStarRepository = (id: number) => {
  return request.post<{ data: ToggleStarResponse }>(`/repo/${id}/star`)
}

// Fork仓库
export const forkRepository = (id: number) => {
  return request.post<{ data: Repository }>(`/repo/${id}/fork`)
}
