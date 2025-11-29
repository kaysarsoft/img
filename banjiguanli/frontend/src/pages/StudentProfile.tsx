import { Component, createEffect, createSignal } from 'solid-js'
import { useNavigate } from '@solidjs/router'

interface User {
  id: number
  username: string
  name: string
  role: string
  class_id: number
}

const StudentProfile: Component = () => {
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
              onClick={() => {
                localStorage.removeItem('token')
                localStorage.removeItem('user')
                navigate('/login')
              }}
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
              <a href="/" class="block py-3 px-2 text-gray-600 hover:text-blue-600">
                首页
              </a>
            </li>
            <li>
              <a href="/student/profile" class="block py-3 px-2 text-blue-600 border-b-2 border-blue-600">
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
          </ul>
        </div>
      </nav>

      <main class="container mx-auto p-4">
        <h2 class="text-xl font-semibold mb-4">个人信息</h2>
        <div class="bg-white rounded-lg shadow-md p-6">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <h3 class="text-lg font-medium text-gray-700 mb-4">基本信息</h3>
              <div class="space-y-3">
                <div class="flex justify-between">
                  <span class="text-gray-600">姓名:</span>
                  <span class="font-medium">{user()?.name}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-600">用户名:</span>
                  <span class="font-medium">{user()?.username}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-600">角色:</span>
                  <span class="font-medium">学生</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-600">班级 ID:</span>
                  <span class="font-medium">{user()?.class_id || '-'}</span>
                </div>
              </div>
            </div>
            <div>
              <h3 class="text-lg font-medium text-gray-700 mb-4">其他信息</h3>
              <div class="space-y-3">
                <div class="flex justify-between">
                  <span class="text-gray-600">性别:</span>
                  <span class="font-medium">-</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-600">出生日期:</span>
                  <span class="font-medium">-</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-600">成绩:</span>
                  <span class="font-medium">-</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-600">是否优秀:</span>
                  <span class="font-medium">-</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>
  )
}

export default StudentProfile