import { useState, useEffect } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import { useUserStore } from '../store/userStore'

export default function Login() {
  const [account, setAccount] = useState('')
  const [password, setPassword] = useState('')
  const [remember, setRemember] = useState(false)
  const [formErrors, setFormErrors] = useState<{ account?: string; password?: string }>({})
  
  const { login, loading, error, clearError, isAuthenticated } = useUserStore()
  const navigate = useNavigate()

  // 如果已经登录，跳转到首页
  useEffect(() => {
    if (isAuthenticated) {
      navigate('/')
    }
    clearError()
  }, [isAuthenticated, navigate, clearError])

  // 表单验证
  const validateForm = () => {
    const errors: { account?: string; password?: string } = {}
    if (!account.trim()) {
      errors.account = '请输入用户名或邮箱'
    }
    if (!password) {
      errors.password = '请输入密码'
    } else if (password.length < 6) {
      errors.password = '密码长度不能少于6位'
    }
    setFormErrors(errors)
    return Object.keys(errors).length === 0
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!validateForm()) return
    
    try {
      await login(account, password, remember)
      navigate('/')
    } catch (err) {
      // 错误已经在store里处理了
      console.error('登录失败', err)
    }
  }

  return (
    <div className="max-w-md mx-auto bg-white dark:bg-gray-900 rounded-lg shadow p-8">
      <h2 className="text-2xl font-bold text-center mb-6">登录 GuyHub</h2>
      
      {/* 全局错误提示 */}
      {error && (
        <div className="mb-4 p-3 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 text-red-600 dark:text-red-400 rounded-md text-sm">
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">用户名/邮箱</label>
          <input
            type="text"
            value={account}
            onChange={(e) => {
              setAccount(e.target.value)
              if (formErrors.account) setFormErrors({ ...formErrors, account: undefined })
            }}
            className={`w-full px-3 py-2 border rounded-md dark:bg-gray-800 ${
              formErrors.account ? 'border-red-500 dark:border-red-500' : 'border-gray-300 dark:border-gray-700'
            }`}
            required
          />
          {formErrors.account && (
            <p className="mt-1 text-xs text-red-600 dark:text-red-400">{formErrors.account}</p>
          )}
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">密码</label>
          <input
            type="password"
            value={password}
            onChange={(e) => {
              setPassword(e.target.value)
              if (formErrors.password) setFormErrors({ ...formErrors, password: undefined })
            }}
            className={`w-full px-3 py-2 border rounded-md dark:bg-gray-800 ${
              formErrors.password ? 'border-red-500 dark:border-red-500' : 'border-gray-300 dark:border-gray-700'
            }`}
            required
          />
          {formErrors.password && (
            <p className="mt-1 text-xs text-red-600 dark:text-red-400">{formErrors.password}</p>
          )}
        </div>

        <div className="flex items-center justify-between">
          <div className="flex items-center">
            <input
              id="remember"
              type="checkbox"
              checked={remember}
              onChange={(e) => setRemember(e.target.checked)}
              className="h-4 w-4 text-primary focus:ring-primary border-gray-300 rounded"
            />
            <label htmlFor="remember" className="ml-2 block text-sm text-gray-700 dark:text-gray-300">
              记住我
            </label>
          </div>
          <a href="#" className="text-sm text-primary hover:underline">
            忘记密码？
          </a>
        </div>

        <button
          type="submit"
          disabled={loading}
          className="w-full bg-primary text-white py-2 rounded-md hover:bg-primary/90 transition font-medium disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {loading ? '登录中...' : '登录'}
        </button>
      </form>
      <div className="text-center mt-4 text-sm text-gray-600 dark:text-gray-400">
        还没有账号？ <Link to="/register" className="text-primary hover:underline">立即注册</Link>
      </div>
    </div>
  )
}
