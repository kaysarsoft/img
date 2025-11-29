import { Component, createEffect, createSignal } from 'solid-js'
import { useNavigate } from '@solidjs/router'

interface User {
  id: number
  username: string
  name: string
  role: string
  class_id: number
}

interface Violation {
  id: number
  student_id: number
  type: string
  description: string
  date: string
  created_by: number
  created_at: string
}

const StudentViolations: Component = () => {
  const [user, setUser] = createSignal<User | null>(null)
  const [violations, setViolations] = createSignal<Violation[]>([])
  const [loading, setLoading] = createSignal(true)
  const navigate = useNavigate()

  createEffect(() => {
    const userStr = localStorage.getItem('user')
    if (!userStr) {
      navigate('/login')
      return
    }
    const parsedUser = JSON.parse(userStr)
    setUser(parsedUser)
    fetchViolations(parsedUser.id)
  })

  const fetchViolations = async (studentId: number) => {
    setLoading(true)
    try {
      const response = await fetch(`/api/students/${studentId}/violations`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('token')}`,
        },
      })
      if (response.ok) {
        const data = await response.json()
        setViolations(data)
      }
    } catch (err) {
      console.error('获取违纪记录失败:', err)
    } finally {
      setLoading(false)
    }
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
              <a href="/student/profile" class="block py-3 px-2 text-gray-600 hover:text-blue-600">
                个人信息
              </a>
            </li>
            <li>
              <a href="/student/violations" class="block py-3 px-2 text-blue-600 border-b-2 border-blue-600">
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
        <h2 class="text-xl font-semibold mb-4">我的违纪记录</h2>
        
        {loading() ? (
          <div class="text-center py-8">加载中...</div>
        ) : violations().length === 0 ? (
          <div class="bg-white rounded-lg shadow-md p-6 text-center">
            暂无违纪记录
          </div>
        ) : (
          <div class="bg-white rounded-lg shadow-md overflow-hidden">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    类型
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    描述
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    日期
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    记录时间
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                {violations().map((violation) => (
                  <tr key={violation.id}>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm font-medium text-gray-900">{violation.type}</div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-500">{violation.description}</div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-500">
                        {new Date(violation.date).toLocaleDateString()}
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-500">
                        {new Date(violation.created_at).toLocaleString()}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </main>
    </div>
  )
}

export default StudentViolations