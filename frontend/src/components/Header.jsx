import { Menu, LogOut, User, Bell, ChevronDown, CheckCheck } from 'lucide-react'
import { useState, useEffect, useCallback } from 'react'
import { useNavigate, useLocation } from 'react-router-dom'
import { formatDistanceToNow } from 'date-fns'
import { useAuth } from '../context/AuthContext'
import api from '../services/api'
import Avatar from './Avatar'

export default function Header({ onMenuClick, sidebarOpen, user }) {
  const navigate = useNavigate()
  const location = useLocation()
  const { logout } = useAuth()
  const [profileOpen, setProfileOpen] = useState(false)
  const [notifOpen, setNotifOpen] = useState(false)
  const [notifications, setNotifications] = useState([])
  const [unreadCount, setUnreadCount] = useState(0)

  const fetchNotifications = useCallback(async () => {
    try {
      const [listRes, countRes] = await Promise.all([
        api.get('/notifications?page=1&limit=10'),
        api.get('/notifications/unread-count'),
      ])
      setNotifications(listRes.data.data || [])
      setUnreadCount(countRes.data.data?.unread_count ?? countRes.data.data?.count ?? 0)
    } catch {
      setNotifications([])
      setUnreadCount(0)
    }
  }, [])

  useEffect(() => {
    fetchNotifications()
  }, [location.pathname, fetchNotifications])

  const handleMarkRead = async (notification) => {
    if (!notification.is_read) {
      try {
        await api.patch(`/notifications/${notification.id}/read`)
        setUnreadCount((c) => Math.max(0, c - 1))
        setNotifications((items) => items.map((n) => (n.id === notification.id ? { ...n, is_read: true } : n)))
      } catch { /* keep UI unchanged on failure */ }
    }
  }

  const handleMarkAllRead = async () => {
    try {
      await api.patch('/notifications/read-all')
      setUnreadCount(0)
      setNotifications((items) => items.map((n) => ({ ...n, is_read: true })))
    } catch { /* ignore */ }
  }

  const handleLogout = async () => {
    await logout()
    navigate('/login')
  }

  return (
    <header className="sticky top-0 z-30 bg-white border-b border-gray-200 shadow-sm">
      <div className="flex items-center justify-between h-16 px-4 lg:px-6">
        <div className="flex min-w-0 items-center space-x-4">
          <button
            onClick={onMenuClick}
            className="rounded-lg p-2 transition-colors hover:bg-gray-100 lg:hidden"
            aria-label="Toggle menu"
            aria-expanded={sidebarOpen}
            aria-controls="sidebar"
          >
            <Menu className="w-6 h-6 text-gray-600" />
          </button>
          <h1 className="hidden truncate text-lg font-semibold text-gray-900 sm:block lg:text-xl">
            Government Institutional Management System
          </h1>
        </div>

        <div className="flex items-center space-x-3">
          <div className="relative">
            <button
              onClick={() => setNotifOpen(!notifOpen)}
              className="relative rounded-lg p-2 transition-colors hover:bg-gray-100"
              aria-label="Notifications"
              aria-expanded={notifOpen}
            >
              <Bell className="w-5 h-5 text-gray-600" />
              {unreadCount > 0 && (
                <span className="absolute -top-1 -right-1 inline-flex min-w-[18px] items-center justify-center rounded-full bg-red-500 px-1 py-0.5 text-[10px] font-semibold text-white">
                  {unreadCount > 99 ? '99+' : unreadCount}
                </span>
              )}
            </button>

            {notifOpen && (
              <>
                <div className="fixed inset-0 z-40" onClick={() => setNotifOpen(false)} aria-hidden="true" />
                <div className="absolute right-0 z-50 mt-2 w-80 max-w-[90vw] rounded-lg border border-gray-100 bg-white py-1 shadow-lg">
                  <div className="flex items-center justify-between border-b border-gray-100 px-4 py-2">
                    <p className="text-sm font-semibold text-gray-900">Notifications</p>
                    {unreadCount > 0 && (
                      <button type="button" onClick={handleMarkAllRead} className="flex items-center text-xs text-primary-700 hover:underline">
                        <CheckCheck className="mr-1 h-3.5 w-3.5" /> Mark all read
                      </button>
                    )}
                  </div>
                  <div className="max-h-80 overflow-y-auto">
                    {notifications.length > 0 ? (
                      notifications.map((notification) => (
                        <button
                          key={notification.id}
                          type="button"
                          onClick={() => handleMarkRead(notification)}
                          className="block w-full px-4 py-2 text-left hover:bg-gray-50"
                        >
                          <p className={`text-sm ${notification.is_read ? 'text-gray-600' : 'font-medium text-gray-900'}`}>{notification.title}</p>
                          <p className="text-sm text-gray-500">{notification.message}</p>
                          <p className="text-xs text-gray-400">
                            {formatDistanceToNow(new Date(notification.created_at), { addSuffix: true })}
                            {!notification.is_read && <span className="ml-2 inline-block h-2 w-2 rounded-full bg-primary-600" />}
                          </p>
                        </button>
                      ))
                    ) : (
                      <p className="px-4 py-6 text-center text-sm text-gray-500">No notifications</p>
                    )}
                  </div>
                  <button
                    type="button"
                    onClick={() => { setNotifOpen(false); navigate('/notifications') }}
                    className="block w-full border-t border-gray-100 px-4 py-2 text-center text-sm text-primary-700 hover:bg-gray-50"
                  >
                    View all notifications
                  </button>
                </div>
              </>
            )}
          </div>

          <div className="relative">
            <button
              onClick={() => setProfileOpen(!profileOpen)}
              className="flex items-center space-x-2 p-1 rounded-lg hover:bg-gray-100 transition-colors"
              aria-label="User menu"
              aria-expanded={profileOpen}
            >
              <Avatar user={user} className="h-8 w-8" />
              <span className="hidden md:block text-sm font-medium text-gray-700">{user?.full_name}</span>
              <ChevronDown className="w-4 h-4 text-gray-500" />
            </button>

            {profileOpen && (
              <div className="absolute right-0 mt-2 w-48 bg-white rounded-lg shadow-lg border border-gray-100 py-1 z-50">
                <div className="flex items-center gap-2 border-b border-gray-100 px-4 py-2">
                  <Avatar user={user} className="h-9 w-9" />
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium text-gray-900">{user?.full_name}</p>
                    <p className="text-xs text-gray-500 capitalize">{user?.role_name?.toLowerCase().replace('_', ' ')}</p>
                  </div>
                </div>
                <button
                  onClick={() => { navigate('/profile'); setProfileOpen(false); }}
                  className="w-full flex items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  <User className="w-4 h-4 mr-3" />
                  Profile
                </button>
                <button
                  onClick={handleLogout}
                  className="w-full flex items-center px-4 py-2 text-sm text-red-600 hover:bg-gray-100"
                >
                  <LogOut className="w-4 h-4 mr-3" />
                  Sign out
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
    </header>
  )
}