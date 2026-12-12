import { useState, useEffect, useCallback } from 'react'
import { NavLink, useLocation } from 'react-router-dom'
import {
  LayoutDashboard, Users, UserCog, Building2, UserPlus, FileText,
  Activity, BarChart3, Settings, ChevronLeft, ChevronRight, X, Bell,
  Clock, CheckCircle2, User
} from 'lucide-react'
import { useAuth } from '../context/AuthContext'
import api from '../services/api'
import Avatar from './Avatar'

const ALL = ['SUPER_ADMIN', 'ADMIN', 'DEPARTMENT_HEAD', 'OFFICER']

const sections = [
  {
    heading: 'OVERVIEW',
    items: [
      { name: 'Dashboard', href: '/dashboard', icon: LayoutDashboard, roles: ALL },
      { name: 'Notifications', href: '/notifications', icon: Bell, roles: ALL, badge: 'unread' },
    ],
  },
  {
    heading: 'HUMAN RESOURCE MANAGEMENT',
    items: [
      { name: 'Employees', href: '/employees', icon: UserPlus, roles: ALL },
      { name: 'Departments', href: '/departments', icon: Building2, roles: ['SUPER_ADMIN', 'ADMIN', 'DEPARTMENT_HEAD'] },
      { name: 'Attendance', href: '/attendance', icon: Clock, roles: ALL },
    ],
  },
  {
    heading: 'ADMINISTRATION',
    items: [
      { name: 'Users', href: '/users', icon: Users, roles: ['SUPER_ADMIN', 'ADMIN'] },
      { name: 'Roles & Permissions', href: '/roles', icon: UserCog, roles: ['SUPER_ADMIN'] },
      { name: 'Records & Documents', href: '/records', icon: FileText, roles: ALL },
      { name: 'Document Approvals', href: '/approvals', icon: CheckCircle2, roles: ALL },
    ],
  },
  {
    heading: 'MONITORING & REPORTING',
    items: [
      { name: 'Activity Logs', href: '/activity-logs', icon: Activity, roles: ['SUPER_ADMIN', 'ADMIN'] },
      { name: 'Reports', href: '/reports', icon: BarChart3, roles: ['SUPER_ADMIN', 'ADMIN', 'DEPARTMENT_HEAD'] },
    ],
  },
  {
    heading: 'SYSTEM',
    items: [
      { name: 'System Settings', href: '/settings', icon: Settings, roles: ['SUPER_ADMIN', 'ADMIN'] },
      { name: 'Profile', href: '/profile', icon: User, roles: ALL },
    ],
  },
]

export default function Sidebar({ isOpen, onClose }) {
  const { user } = useAuth()
  const location = useLocation()
  const [collapsed, setCollapsed] = useState(false)
  const [unreadCount, setUnreadCount] = useState(0)
  const [publicSettings, setPublicSettings] = useState(null)

  useEffect(() => {
    const mq = window.matchMedia('(min-width: 1024px)')
    const onBreakpointChange = () => {
      if (!mq.matches) setCollapsed(false)
    }
    mq.addEventListener('change', onBreakpointChange)
    return () => mq.removeEventListener('change', onBreakpointChange)
  }, [])

  const fetchUnread = useCallback(async () => {
    try {
      const res = await api.get('/notifications/unread-count')
      setUnreadCount(res.data.data?.unread_count ?? res.data.data?.count ?? 0)
    } catch {
      setUnreadCount(0)
    }
  }, [])

  useEffect(() => {
    fetchUnread()
  }, [location.pathname, fetchUnread])

  useEffect(() => {
    api.get('/settings/public')
      .then((res) => setPublicSettings(res.data.data))
      .catch(() => setPublicSettings(null))
  }, [])

  const role = user?.role_name
  const visibleSections = sections
    .map((section) => ({
      ...section,
      items: section.items.filter((item) => item.roles.includes(role)),
    }))
    .filter((section) => section.items.length > 0)

  return (
    <>
      <aside
        id="sidebar"
        className={`fixed top-0 left-0 z-50 h-screen w-64 shrink-0 border-r border-gray-200 bg-white transition-transform duration-300 lg:sticky lg:top-0 lg:translate-x-0 ${isOpen ? 'translate-x-0' : '-translate-x-full pointer-events-none lg:pointer-events-auto'} ${collapsed ? 'lg:w-20' : 'lg:w-64'}`}
        aria-label="Sidebar navigation"
      >
        <div className="flex flex-col h-full">
          <div className="flex items-center justify-between h-16 px-4 border-b border-gray-200">
            {!collapsed && (
              <NavLink to="/dashboard" className="flex min-w-0 items-center space-x-2">
                {publicSettings?.has_logo ? (
                  <img src="/api/v1/settings/logo" alt="Institution logo" className="h-8 w-8 rounded-lg object-contain" />
                ) : (
                  <div className="w-8 h-8 bg-primary-700 rounded-lg flex items-center justify-center shrink-0">
                    <Building2 className="w-5 h-5 text-white" />
                  </div>
                )}
                <span className="font-bold text-primary-900 text-lg truncate">GIMS</span>
              </NavLink>
            )}
            <div className="flex items-center gap-1">
              <button
                onClick={onClose}
                className="rounded-lg p-1.5 transition-colors hover:bg-gray-100 lg:hidden"
                aria-label="Close menu"
              >
                <X className="w-5 h-5 text-gray-600" />
              </button>
              <button
                onClick={() => setCollapsed(!collapsed)}
                className="hidden rounded-lg p-1 transition-colors hover:bg-gray-100 lg:block"
                aria-label={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
              >
                {collapsed ? <ChevronRight className="w-5 h-5" /> : <ChevronLeft className="w-5 h-5" />}
              </button>
            </div>
          </div>

          <nav className="flex-1 px-3 py-4 space-y-5 overflow-y-auto" role="navigation" aria-label="Main navigation">
            {visibleSections.map((section) => (
              <div key={section.heading}>
                {!collapsed && (
                  <p className="px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wider text-gray-400">
                    {section.heading}
                  </p>
                )}
                <div className="space-y-1">
                  {section.items.map((item) => {
                    const isActive = location.pathname === item.href || location.pathname.startsWith(item.href + '/')
                    const showBadge = item.badge === 'unread' && unreadCount > 0
                    return (
                      <NavLink
                        key={item.name}
                        to={item.href}
                        onClick={onClose}
                        className={`flex items-center px-3 py-2.5 rounded-lg text-sm font-medium transition-colors ${
                          isActive
                            ? 'bg-primary-50 text-primary-700'
                            : 'text-gray-600 hover:bg-gray-100 hover:text-gray-900'
                        } ${collapsed ? 'justify-center' : ''}`}
                        title={collapsed ? item.name : undefined}
                        aria-current={isActive ? 'page' : undefined}
                      >
                        <item.icon className="w-5 h-5 mr-3 flex-shrink-0" aria-hidden="true" />
                        {!collapsed && <span className="flex-1 truncate">{item.name}</span>}
                        {showBadge && (
                          <span className="ml-2 inline-flex min-w-[20px] items-center justify-center rounded-full bg-red-500 px-1.5 py-0.5 text-[11px] font-semibold text-white">
                            {unreadCount > 99 ? '99+' : unreadCount}
                          </span>
                        )}
                      </NavLink>
                    )
                  })}
                </div>
              </div>
            ))}
          </nav>

          <div className="p-3 border-t border-gray-200">
            {!collapsed && (
              <div className="px-3 py-2">
                <p className="text-xs text-gray-500 uppercase tracking-wider">Account</p>
                <div className="mt-2 flex items-center space-x-3">
                  <Avatar user={user} className="h-8 w-8 shrink-0" />
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-medium text-gray-900 truncate">{user?.full_name}</p>
                    <p className="text-xs text-gray-500 capitalize">{user?.role_name?.toLowerCase().replace('_', ' ')}</p>
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>
      </aside>
    </>
  )
}
