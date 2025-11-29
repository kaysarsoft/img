import { Component } from 'solid-js'
import { Router, Route, Routes } from '@solidjs/router'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import StudentProfile from './pages/StudentProfile'
import StudentViolations from './pages/StudentViolations'
import StudentRewards from './pages/StudentRewards'
import StudentLeaves from './pages/StudentLeaves'

const App: Component = () => {
  return (
    <Router>
      <div class="min-h-screen bg-gray-100">
        <Routes>
          <Route path="/login" component={Login} />
          <Route path="/" component={Dashboard} />
          <Route path="/student/profile" component={StudentProfile} />
          <Route path="/student/violations" component={StudentViolations} />
          <Route path="/student/rewards" component={StudentRewards} />
          <Route path="/student/leaves" component={StudentLeaves} />
        </Routes>
      </div>
    </Router>
  )
}

export default App