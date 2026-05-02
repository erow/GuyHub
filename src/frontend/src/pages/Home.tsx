export default function Home() {
  return (
    <div className="text-center py-20">
      <h1 className="text-5xl font-bold mb-6">欢迎来到 GuyHub</h1>
      <p className="text-xl text-gray-600 dark:text-gray-400 mb-8">面向开发者的开源代码托管平台</p>
      <div className="flex justify-center gap-4">
        <a href="/register" className="bg-primary text-white px-6 py-3 rounded-lg text-lg font-medium hover:bg-primary/90 transition">
          免费注册
        </a>
        <a href="/login" className="border border-gray-300 dark:border-gray-700 px-6 py-3 rounded-lg text-lg font-medium hover:bg-gray-100 dark:hover:bg-gray-800 transition">
          登录
        </a>
      </div>
    </div>
  )
}
