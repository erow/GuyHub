import { useState, useEffect } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import { useUserStore } from '../store/userStore'

export default function Register() {
  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [formErrors, setFormErrors] = useState<{
    username?: string
    email?: string
    password?: string
    confirmPassword?: string
  }>({})

  const { register, loading, error, clearError, isAuthenticated } = useUserStore()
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
    const errors: typeof formErrors = {}
    // 用户名验证
    const usernameRegex = /^[a-zA-Z0-9_]{3,20}$/
    if (!username.trim()) {
      errors.username = '请输入用户名'
    } else if (!usernameRegex.test(username)) {
      errors.username = '用户名长度3-20位，仅支持字母、数字、下划线'
    }
    // 邮箱验证
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
    if (!email.trim()) {
      errors.email = '请输入邮箱'
    } else if (!emailRegex.test(email)) {
      errors.email = '请输入有效的邮箱地址'
    }
    // 密码验证
    if (!password) {
      errors.password = '请输入密码'
    } else if (password.length < 6 || password.length > 32) {
      errors.password = '密码长度6-32位'
    }
    // 确认密码验证
    if (!confirmPassword) {
      errors.confirmPassword = '请输入确认密码'
    } else if (password !== confirmPassword) {
      errors.confirmPassword = '两次输入的密码不一致'
    }
    setFormErrors(errors)
    return Object.keys(errors).length === 0
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!validateForm()) return

    try {
      await register(username, email, password, confirmPassword)
      navigate('/')
    } catch (err) {
      console.error('注册失败', err)
    }
  }

  return (
    <div className="max-w-md mx-auto bg-white dark:bg-gray-900 rounded-lg shadow p-8">
      <h2 className="text-2xl font-bold text-center mb-6">注册 GuyHub</h2>

      {/* 全局错误提示 */}
      {error && (
        <div className="mb-4 p-3 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 text-red-600 dark:text-red-400 rounded-md text-sm">
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">用户名</label>
          <input
            type="text"
            value={username}
            onChange={(e) => {
              setUsername(e.target.value)
              if (formErrors.username) setFormErrors({ ...formErrors, username: undefined })
            }}
            className={`w-full px-3 py-2 border rounded-md dark:bg-gray-800 ${
              formErrors.username ? 'border-red-500 dark:border-red-500' : 'border-gray-300 dark:border-gray-700'
            }`}
            required
          />
          {formErrors.username && (
            <p className="mt-1 text-xs text-red-600 dark:text-red-400">{formErrors.username}</p>
          )}
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">邮箱</label>
          <input
            type="email"
            value={email}
            onChange={(e) => {
              setEmail(e.target.value)
              if (formErrors.email) setFormErrors({ ...formErrors, email: undefined })
            }}
            className={`w-full px-3 py-2 border rounded-md dark:bg-gray-800 ${
              formErrors.email ? 'border-red-500 dark:border-red-500' : 'border-gray-300 dark:border-gray-700'
            }`}
            required
          />
          {formErrors.email && (
            <p className="mt-1 text-xs text-red-600 dark:text-red-400">{formErrors.email}</p>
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
              // 当密码变化时，重新验证确认密码
              if (confirmPassword && e.target.value !== confirmPassword) {
                setFormErrors(prev => ({ ...prev, confirmPassword: '两次输入的密码不一致' }))
              } else if (confirmPassword) {
                setFormErrors(prev => ({ ...prev, confirmPassword: undefined }))
              }
            }}
            className={`w-full px-3 py-2 border rounded-md dark:bg-gray-800 ${
              formErrors.password ? 'border-red-500 dark:border-red-500' : 'border-gray-300 dark:border-gray-700'
            }`}
            required
            minLength={6}
          />
          {formErrors.password && (
            <p className="mt-1 text-xs text-red-600 dark:text-red-400">{formErrors.password}</p>
          )}
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">确认密码</label>
          <input
            type="password"
            value={confirmPassword}
            onChange={(e) => {
              setConfirmPassword(e.target.value)
              if (formErrors.confirmPassword) {
                if (e.target.value === password) {
                  setFormErrors({ ...formErrors, confirmPassword: undefined })
                } else {
                  setFormErrors({ ...formErrors, confirmPassword: '两次输入的密码不一致' })
                }
              }
            }}
            className={`w-full px-3 py-2 border rounded-md dark:bg-gray-800 ${
              formErrors.confirmPassword ? 'border-red-500 dark:border-red-500' : 'border-gray-300 dark:border-gray-700'
            }`}
            required
            minLength={6}
          />
          {formErrors.confirmPassword && (
            <p className="mt-1 text-xs text-red-600 dark:text-red-400">{formErrors.confirmPassword}</p>
          )}
        </div>
        <button
          type="submit"
          disabled={loading}
          className="w-full bg-primary text-white py-2 rounded-md hover:bg-primary/90 transition font-medium disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {loading ? '注册中...' : '注册'}
        </button>
      </form>
      <div className="text-center mt-4 text-sm text-gray-600 dark:text-gray-400">
        已有账号？ <Link to="/login" className="text-primary hover:underline">立即登录</Link>
      </div>
    </div>
  )
}
