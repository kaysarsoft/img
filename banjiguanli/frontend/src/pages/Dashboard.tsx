import { Component, createEffect, createSignal } from 'solid-js'
import { useNavigate } from '@solidjs/router'

interface User {
  id: number
  username: string
  name: string
  role: string
  class_id: number
}

const Dashboard: Component = () => {
  const [user, setUser] = createSignal<User | null>(null)
  const navigate = useNavigate()

  createEffect(() => {
    const userStr = localStorage.getItem('user')
    if (!userStr) {
      navigate('/login')
      return
    }
    setUser(JSON.parse(userStr))
  })

  const handleLogout = () => {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    navigate('/login')
  }

  if (!user()) {
    return <div>加载中...</div>
  }

  return (
    <div class="min-h-screen bg-gray-100">
      <header class="bg-blue-600 text-white p-4">
        <div class="container mx-auto flex justify-between items-center">
          <h1 class="text-2xl font-bold">班级管理系统</h1>
          <div class="flex items-center space-x-4">
            <span class="text-sm">欢迎, {user()?.name}</span>
            <button
              onClick={handleLogout}
              class="bg-red-500 hover:bg-red-600 text-white px-3 py-1 rounded text-sm"
            >
              退出登录
            </button>
          </div>
        </div>
      </header>

      <nav class="bg-white shadow-md">
        <div class="container mx-auto px-4">
          <ul class="flex space-x-4">
            <li>
              <a href="/" class="block py-3 px-2 text-blue-600 border-b-2 border-blue-600">
                首页
              </a>
            </li>
            {user()?.role === 'student' && (
              <>
                <li>
                  <a href="/student/profile" class="block py-3 px-2 text-gray-600 hover:text-blue-600">
                    个人信息
                  </a>
                </li>
                <li>
                  <a href="/student/violations" class="block py-3 px-2 text-gray-600 hover:text-blue-600">
                    违纪记录
                  </a>
                </li>
                <li>
                  <a href="/student/rewards" class="block py-3 px-2 text-gray-600 hover:text-blue-600">
                    嘉奖记录
                  </a>
                </li>
                <li>
                  <a href="/student/leaves" class="block py-3 px-2 text-gray-600 hover:text-blue-600">
                    请假管理
                  </a>
                </li>
              </>
            )}
          </ul>
        </div>
      </nav>

      <main class="container mx-auto p-4">
        <h2 class="text-xl font-semibold mb-4">欢迎使用班级管理系统</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <div class="bg-white p-6 rounded-lg shadow-md">
            <h3 class="text-lg font-medium text-gray-700 mb-2">我的角色</h3>
            <p class="text-2xl font-bold text-blue-600">
              {user()?.role === 'admin' ? '管理员' : user()?.role === 'teacher' ? '老师' : '学生'}
            </p>
          </div>
          <div class="bg-white p-6 rounded-lg shadow-md">
            <h3 class="text-lg font-medium text-gray-700 mb-2">用户名</h3>
            <p class="text-2xl font-bold text-blue-600">{user()?.username}</p>
          </div>
          <div class="bg-white p-6 rounded-lg shadow-md">
            <h3 class="text-lg font-medium text-gray-700 mb-2">姓名</h3>
            <p class="text-2xl font-bold text-blue-600">{user()?.name}</p>
          </div>
          <div class="bg-white p-6 rounded-lg shadow-md">
            <h3 class="text-lg font-medium text-gray-700 mb-2">班级 ID</h3>
            <p class="text-2xl font-bold text-blue-600">{user()?.class_id || '-'}</p>
          </div>
        </div>
      </main>
    </div>
  )
}

export default Dashboard