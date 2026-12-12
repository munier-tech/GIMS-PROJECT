import { Outlet, Navigate, useLocation } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import Sidebar from './Sidebar'
import Header from './Header'
import { useState, useEffect } from 'react'

const roleRoutes = {
  SUPER_ADMIN: ['/dashboard', '/notifications', '/users', '/roles', '/departments', '/employees', '/attendance', '/records', '/approvals', '/activity-logs', '/reports', '/settings', '/profile'],
  ADMIN: ['/dashboard', '/notifications', '/users', '/departments', '/employees', '/attendance', '/records', '/approvals', '/activity-logs', '/reports', '/settings', '/profile'],
  DEPARTMENT_HEAD: ['/dashboard', '/notifications', '/employees', '/departments', '/attendance', '/records', '/approvals', '/reports', '/profile'],
  OFFICER: ['/dashboard', '/notifications', '/employees', '/attendance', '/records', '/approvals', '/profile'],
}

export default function Layout() {
  const { user, loading } = useAuth()
  const location = useLocation()
  const [sidebarOpen, setSidebarOpen] = useState(false)

  useEffect(() => {
    setSidebarOpen(false)
  }, [location.pathname])

  useEffect(() => {
    if (!sidebarOpen) return
    const mq = window.matchMedia('(min-width: 1024px)')
    const onBreakpointChange = () => {
      if (mq.matches) setSidebarOpen(false)
    }
    onBreakpointChange()
    mq.addEventListener('change', onBreakpointChange)
    const onKeyDown = (e) => {
      if (e.key === 'Escape') setSidebarOpen(false)
    }
    document.addEventListener('keydown', onKeyDown)
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      mq.removeEventListener('change', onBreakpointChange)
      document.removeEventListener('keydown', onKeyDown)
      document.body.style.overflow = previousOverflow
    }
  }, [sidebarOpen])

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-50">
        <div className="animate-spin rounded-full h-12 w-12 border-4 border-primary-600 border-t-transparent"></div>
      </div>
    )
  }

  if (!user) {
    return <Navigate to="/login" replace />
  }

  const allowedRoutes = roleRoutes[user.role_name] || []
  const isAllowed = allowedRoutes.some(route => location.pathname.startsWith(route))

  if (!isAllowed && location.pathname !== '/') {
    return <Navigate to="/dashboard" replace />
  }

  return (
    <div className="flex min-h-screen bg-gray-50">
      <Sidebar isOpen={sidebarOpen} onClose={() => setSidebarOpen(false)} />
      <div className="flex min-h-screen min-w-0 flex-1 flex-col">
        <Header onMenuClick={() => setSidebarOpen((open) => !open)} sidebarOpen={sidebarOpen} user={user} />
        <main className="flex-1 p-4 lg:p-6">
          <Outlet />
        </main>
      </div>
      {sidebarOpen && (
        <div className="fixed inset-0 z-40 bg-black/50 lg:hidden" onClick={() => setSidebarOpen(false)} aria-hidden="true" />
      )}
    </div>
  )
}