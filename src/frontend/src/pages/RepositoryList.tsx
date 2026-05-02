import { useState, useEffect, useCallback } from 'react'
import { Link } from 'react-router-dom'
import { getRepositoryList, getStarredRepositories } from '../api/repository'
import type { Repository } from '../api/repository'

const RepositoryList = () => {
  const [activeTab, setActiveTab] = useState<'personal' | 'public' | 'starred'>('personal')
  const [repositories, setRepositories] = useState<Repository[]>([])
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)

  const fetchRepositories = useCallback(async () => {
    setLoading(true)
    try {
      let res
      if (activeTab === 'starred') {
        res = await getStarredRepositories({ page, page_size: 10 })
      } else {
        res = await getRepositoryList({ page, page_size: 10, type: activeTab })
      }
      setRepositories(res.data.list)
      setTotal(res.data.total)
    } catch (error) {
      console.error('获取仓库列表失败:', error)
    } finally {
      setLoading(false)
    }
  }, [activeTab, page])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    fetchRepositories()
  }, [activeTab, page, fetchRepositories])

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-3xl font-bold">仓库列表</h1>
        <Link
          to="/repo/create"
          className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md transition-colors"
        >
          新建仓库
        </Link>
      </div>

      <div className="border-b border-gray-200 mb-6">
        <nav className="-mb-px flex space-x-8">
          <button
            onClick={() => { setActiveTab('personal'); setPage(1); }}
            className={`py-2 px-1 border-b-2 font-medium text-sm ${
              activeTab === 'personal'
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            }`}
          >
            我的仓库
          </button>
          <button
            onClick={() => { setActiveTab('public'); setPage(1); }}
            className={`py-2 px-1 border-b-2 font-medium text-sm ${
              activeTab === 'public'
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            }`}
          >
            公开仓库
          </button>
          <button
            onClick={() => { setActiveTab('starred'); setPage(1); }}
            className={`py-2 px-1 border-b-2 font-medium text-sm ${
              activeTab === 'starred'
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            }`}
          >
            星标仓库
          </button>
        </nav>
      </div>

      {loading ? (
        <div className="text-center py-8">加载中...</div>
      ) : repositories.length === 0 ? (
        <div className="text-center py-8 text-gray-500">暂无仓库</div>
      ) : (
        <div className="grid gap-4">
          {repositories.map((repo) => (
            <div
              key={repo.id}
              className="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow"
            >
              <div className="flex justify-between items-start">
                <div>
                  <Link
                    to={`/repo/${repo.id}`}
                    className="text-xl font-semibold text-blue-600 hover:underline"
                  >
                    {repo.user.username}/{repo.name}
                  </Link>
                  <p className="text-gray-600 mt-1">{repo.description || '暂无描述'}</p>
                  <div className="flex items-center gap-4 mt-3 text-sm text-gray-500">
                    <span className="flex items-center gap-1">
                      ⭐ {repo.star_count}
                    </span>
                    <span className="flex items-center gap-1">
                      🍴 {repo.fork_count}
                    </span>
                    <span>{repo.is_public ? '公开' : '私有'}</span>
                    <span>创建于 {new Date(repo.created_at).toLocaleDateString()}</span>
                  </div>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {total > 10 && (
        <div className="flex justify-center mt-6 gap-2">
          <button
            onClick={() => setPage(page - 1)}
            disabled={page === 1}
            className="px-3 py-1 border rounded-md disabled:opacity-50"
          >
            上一页
          </button>
          <span className="px-3 py-1">
            第 {page} 页，共 {Math.ceil(total / 10)} 页
          </span>
          <button
            onClick={() => setPage(page + 1)}
            disabled={page >= Math.ceil(total / 10)}
            className="px-3 py-1 border rounded-md disabled:opacity-50"
          >
            下一页
          </button>
        </div>
      )}
    </div>
  )
}

export default RepositoryList
