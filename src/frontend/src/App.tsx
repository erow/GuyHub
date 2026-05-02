import { BrowserRouter as Router, Routes, Route, Link, useNavigate } from 'react-router-dom'
import { useUserStore } from './store/userStore'
import Home from './pages/Home'
import Login from './pages/Login'
import Register from './pages/Register'
import Profile from './pages/Profile'
import RepositoryList from './pages/RepositoryList'
import RepositoryDetail from './pages/RepositoryDetail'

// 路由守卫组件
const ProtectedRoute = ({ children }: { children: React.ReactNode }) => {
  const { user } = useUserStore()
  const navigate = useNavigate()

  if (!user) {
    navigate('/login')
    return null
  }

  return <>{children}</>
}

function App() {
  const { user, logout } = useUserStore()
  const navigate = useNavigate()

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <Router>
      <div className="min-h-screen bg-gray-50 dark:bg-dark text-gray-900 dark:text-white">
        {/* 导航栏 */}
        <nav className="bg-white dark:bg-gray-900 shadow-sm">
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
            <div className="flex justify-between h-16">
              <div className="flex">
                <div className="flex-shrink-0 flex items-center">
                  <span className="text-xl font-bold text-primary">GuyHub</span>
                </div>
                <div className="hidden sm:ml-6 sm:flex sm:space-x-8">
                  <Link to="/" className="border-primary text-gray-900 dark:text-white inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium">
                    首页
                  </Link>
                  {user && (
                    <>
                      <Link to="/repos" className="text-gray-900 dark:text-white inline-flex items-center px-1 pt-1 border-b-2 border-transparent hover:border-primary text-sm font-medium">
                        仓库
                      </Link>
                      <Link to="/profile" className="text-gray-900 dark:text-white inline-flex items-center px-1 pt-1 border-b-2 border-transparent hover:border-primary text-sm font-medium">
                        个人中心
                      </Link>
                    </>
                  )}
                </div>
              </div>
              <div className="hidden sm:ml-6 sm:flex sm:items-center sm:space-x-4">
                {!user ? (
                  <>
                    <Link to="/login" className="text-gray-600 dark:text-gray-300 hover:text-primary px-3 py-2 rounded-md text-sm font-medium">
                      登录
                    </Link>
                    <Link to="/register" className="bg-primary text-white px-4 py-2 rounded-md text-sm font-medium hover:bg-primary/90">
                      注册
                    </Link>
                  </>
                ) : (
                  <button
                    onClick={handleLogout}
                    className="text-gray-600 dark:text-gray-300 hover:text-primary px-3 py-2 rounded-md text-sm font-medium"
                  >
                    退出登录
                  </button>
                )}
              </div>
            </div>
          </div>
        </nav>
        {/* 页面内容 */}
        <main className="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
          <Routes>
            <Route path="/" element={<Home />} />
            <Route path="/login" element={<Login />} />
            <Route path="/register" element={<Register />} />
            <Route path="/profile" element={
              <ProtectedRoute>
                <Profile />
              </ProtectedRoute>
            } />
            <Route path="/repos" element={
              <ProtectedRoute>
                <RepositoryList />
              </ProtectedRoute>
            } />
            <Route path="/repo/:id" element={
              <ProtectedRoute>
                <RepositoryDetail />
              </ProtectedRoute>
            } />
          </Routes>
        </main>
      </div>
    </Router>
  )
}
export default App
