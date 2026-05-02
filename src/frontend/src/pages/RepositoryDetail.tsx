import { useState, useEffect, useCallback } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { getRepositoryDetail, toggleStarRepository, forkRepository, deleteRepository } from '../api/repository'
import type { Repository, ToggleStarResponse } from '../api/repository'
import { useUserStore } from '../store/userStore'

const RepositoryDetail = () => {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const user = useUserStore((state) => state.user)
  const [repository, setRepository] = useState<Repository | null>(null)
  const [loading, setLoading] = useState(false)
  const [actionLoading, setActionLoading] = useState(false)

  const fetchRepository = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const res = await getRepositoryDetail(Number(id))
      setRepository(res.data.repository)
    } catch (error) {
      console.error('获取仓库详情失败:', error)
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    fetchRepository()
  }, [id, fetchRepository])

  const handleToggleStar = async () => {
    if (!id || !repository) return
    setActionLoading(true)
    try {
      const res = await toggleStarRepository(Number(id))
      setRepository({
        ...repository,
        star_count: (res.data as unknown as ToggleStarResponse).star_count,
      })
    } catch (error) {
      console.error('星标操作失败:', error)
    } finally {
      setActionLoading(false)
    }
  }

  const handleFork = async () => {
    if (!id || !repository) return
    setActionLoading(true)
    try {
      const res = await forkRepository(Number(id))
      alert(`Fork成功，已 Fork 到您的账户：${(res.data as unknown as Repository).name}`)
      setRepository({
        ...repository,
        fork_count: repository.fork_count + 1,
      })
    } catch (error: unknown) {
      const err = error as { response?: { data?: { msg?: string } } }
      alert(err.response?.data?.msg || 'Fork失败')
    } finally {
      setActionLoading(false)
    }
  }

  const handleDelete = async () => {
    if (!id || !repository) return
    if (!confirm('确定要删除这个仓库吗？此操作不可恢复。')) return
    setActionLoading(true)
    try {
      await deleteRepository(Number(id))
      alert('删除成功')
      navigate('/repos')
    } catch (error) {
      console.error('删除失败:', error)
    } finally {
      setActionLoading(false)
    }
  }

  const isOwner = user && repository && user.id === repository.user_id

  if (loading) return <div className="container mx-auto px-4 py-8 text-center">加载中...</div>
  if (!repository) return <div className="container mx-auto px-4 py-8 text-center">仓库不存在</div>

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="flex justify-between items-start mb-6">
        <div>
          <h1 className="text-3xl font-bold">
            {repository.user.username}/{repository.name}
          </h1>
          <p className="text-gray-600 mt-2">{repository.description || '暂无描述'}</p>
        </div>
        <div className="flex gap-2">
          <button
            onClick={handleToggleStar}
            disabled={actionLoading}
            className="flex items-center gap-1 px-4 py-2 border border-gray-300 rounded-md hover:bg-gray-50 transition-colors"
          >
            ⭐ {repository.star_count} 星标
          </button>
          <button
            onClick={handleFork}
            disabled={actionLoading}
            className="flex items-center gap-1 px-4 py-2 border border-gray-300 rounded-md hover:bg-gray-50 transition-colors"
          >
            🍴 {repository.fork_count} Fork
          </button>
          {isOwner && (
            <>
              <button className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors">
                编辑
              </button>
              <button
                onClick={handleDelete}
                disabled={actionLoading}
                className="px-4 py-2 bg-red-600 text-white rounded-md hover:bg-red-700 transition-colors"
              >
                删除
              </button>
            </>
          )}
        </div>
      </div>

      <div className="border border-gray-200 rounded-lg p-6">
        <div className="grid grid-cols-2 gap-4 text-sm">
          <div>
            <span className="text-gray-500">可见性：</span>
            <span>{repository.is_public ? '公开' : '私有'}</span>
          </div>
          <div>
            <span className="text-gray-500">创建时间：</span>
            <span>{new Date(repository.created_at).toLocaleString()}</span>
          </div>
          <div>
            <span className="text-gray-500">更新时间：</span>
            <span>{new Date(repository.updated_at).toLocaleString()}</span>
          </div>
          <div>
            <span className="text-gray-500">所有者：</span>
            <span>{repository.user.nickname || repository.user.username}</span>
          </div>
        </div>
      </div>

      <div className="mt-8">
        <div className="border-b border-gray-200 mb-4">
          <nav className="-mb-px flex space-x-8">
            <button className="py-2 px-1 border-b-2 border-blue-500 font-medium text-blue-600 text-sm">
              代码
            </button>
            <button className="py-2 px-1 border-b-2 border-transparent font-medium text-gray-500 hover:text-gray-700 hover:border-gray-300 text-sm">
              Issues
            </button>
            <button className="py-2 px-1 border-b-2 border-transparent font-medium text-gray-500 hover:text-gray-700 hover:border-gray-300 text-sm">
              Pull Requests
            </button>
            <button className="py-2 px-1 border-b-2 border-transparent font-medium text-gray-500 hover:text-gray-700 hover:border-gray-300 text-sm">
              设置
            </button>
          </nav>
        </div>

        <div className="text-center py-12 text-gray-500">
          代码文件功能开发中，敬请期待
        </div>
      </div>
    </div>
  )
}

export default RepositoryDetail
