import { Component, createEffect, createSignal } from 'solid-js'
import { useNavigate } from '@solidjs/router'

interface User {
  id: number
  username: string
  name: string
  role: string
  class_id: number
}

interface Leave {
  id: number
  student_id: number
  start_date: string
  end_date: string
  reason: string
  status: string
  approved_by: number | null
  created_at: string
  approved_by_user?: {
    name: string
  }
}

const StudentLeaves: Component = () => {
  const [user, setUser] = createSignal<User | null>(null)
  const [leaves, setLeaves] = createSignal<Leave[]>([])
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
    fetchLeaves(parsedUser.id)
  })

  const fetchLeaves = async (studentId: number) => {
    setLoading(true)
    try {
      const response = await fetch(`/api/students/${studentId}/leaves`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('token')}`,
        },
      })
      if (response.ok) {
        const data = await response.json()
        setLeaves(data)
      }
    } catch (err) {
      console.error('获取请假记录失败:', err)
    } finally {
      setLoading(false)
    }
  }

  const getStatusText = (status: string) => {
    switch (status) {
      case 'pending':
        return '待审批'
      case 'approved':
        return '已批准'
      case 'rejected':
        return '已拒绝'
      default:
        return status
    }
  }

  const getStatusClass = (status: string) => {
    switch (status) {
      case 'pending':
        return 'bg-yellow-100 text-yellow-800'
      case 'approved':
        return 'bg-green-100 text-green-800'
      case 'rejected':
        return 'bg-red-100 text-red-800'
      default:
        return 'bg-gray-100 text-gray-800'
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
              <a href="/student/leaves" class="block py-3 px-2 text-blue-600 border-b-2 border-blue-600">
                请假管理
              </a>
            </li>
          </ul>
        </div>
      </nav>

      <main class="container mx-auto p-4">
        <h2 class="text-xl font-semibold mb-4">我的请假记录</h2>
        
        {loading() ? (
          <div class="text-center py-8">加载中...</div>
        ) : leaves().length === 0 ? (
          <div class="bg-white rounded-lg shadow-md p-6 text-center">
            暂无请假记录
          </div>
        ) : (
          <div class="bg-white rounded-lg shadow-md overflow-hidden">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    开始日期
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    结束日期
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    原因
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    状态
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    申请时间
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    审批人
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                {leaves().map((leave) => (
                  <tr key={leave.id}>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-900">
                        {new Date(leave.start_date).toLocaleDateString()}
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-900">
                        {new Date(leave.end_date).toLocaleDateString()}
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-500">{leave.reason}</div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span class={`px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${getStatusClass(leave.status)}`}>
                        {getStatusText(leave.status)}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-500">
                        {new Date(leave.created_at).toLocaleString()}
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-gray-500">
                        {leave.approved_by_user?.name || '-'}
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

export default StudentLeaves