import { useState, useEffect, useCallback } from 'react'
import { Bell, CheckCheck, Trash2, Loader2, Eye } from 'lucide-react'
import { formatDistanceToNow } from 'date-fns'
import api from '../services/api'

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || err.response?.data?.error || fallback
}

export default function Notifications() {
  const [notifications, setNotifications] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [unreadOnly, setUnreadOnly] = useState(false)
  const [unreadCount, setUnreadCount] = useState(0)

  const limit = 10

  const fetchNotifications = useCallback(async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({ page: page.toString(), limit: limit.toString() })
      if (unreadOnly) params.append('unread_only', 'true')
      const [listRes, countRes] = await Promise.all([
        api.get(`/notifications?${params}`),
        api.get('/notifications/unread-count'),
      ])
      setNotifications(listRes.data.data || [])
      setTotal(listRes.data.meta?.total || 0)
      setUnreadCount(countRes.data.data?.unread_count ?? countRes.data.data?.count ?? 0)
    } catch {
      setError('Failed to load notifications')
    } finally {
      setLoading(false)
    }
  }, [page, unreadOnly])

  useEffect(() => { fetchNotifications() }, [fetchNotifications])

  const handleMarkRead = async (notification) => {
    try {
      await api.patch(`/notifications/${notification.id}/read`)
      setNotifications((items) => items.map((n) => (n.id === notification.id ? { ...n, is_read: true } : n)))
      setUnreadCount((c) => Math.max(0, c - 1))
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to mark notification as read'))
    }
  }

  const handleMarkAllRead = async () => {
    try {
      await api.patch('/notifications/read-all')
      setNotifications((items) => items.map((n) => ({ ...n, is_read: true })))
      setUnreadCount(0)
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to mark notifications as read'))
    }
  }

  const handleDelete = async (notification) => {
    if (!window.confirm('Delete this notification?')) return
    try {
      await api.delete(`/notifications/${notification.id}`)
      fetchNotifications()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to delete notification'))
    }
  }

  if (loading && notifications.length === 0) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-primary-600" />
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Notifications</h1>
          <p className="text-gray-500">
            {unreadCount > 0 ? `${unreadCount} unread notification${unreadCount === 1 ? '' : 's'}` : 'All caught up'}
          </p>
        </div>
        <button onClick={handleMarkAllRead} className="btn btn-outline" disabled={unreadCount === 0}>
          <CheckCheck className="w-4 h-4 mr-2" />
          Mark all as read
        </button>
      </div>

      {error && (
        <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
      )}

      <div className="flex items-center gap-2">
        <button
          type="button"
          onClick={() => { setUnreadOnly(false); setPage(1) }}
          className={`btn btn-sm ${!unreadOnly ? 'btn-primary' : 'btn-outline'}`}
        >
          All
        </button>
        <button
          type="button"
          onClick={() => { setUnreadOnly(true); setPage(1) }}
          className={`btn btn-sm ${unreadOnly ? 'btn-primary' : 'btn-outline'}`}
        >
          Unread{unreadCount > 0 ? ` (${unreadCount})` : ''}
        </button>
      </div>

      <div className="card divide-y divide-gray-100">
        {notifications.length > 0 ? (
          notifications.map((notification) => (
            <div key={notification.id} className={`flex items-start gap-3 p-4 ${notification.is_read ? '' : 'bg-primary-50/40'}`}>
              <div className={`p-2 rounded-lg ${notification.is_read ? 'bg-gray-100 text-gray-500' : 'bg-primary-100 text-primary-700'}`}>
                <Bell className="w-5 h-5" />
              </div>
              <div className="flex-1 min-w-0">
                <p className={`text-sm ${notification.is_read ? 'text-gray-700' : 'font-medium text-gray-900'}`}>{notification.title}</p>
                <p className="text-sm text-gray-600">{notification.message}</p>
                <p className="text-xs text-gray-400">
                  {formatDistanceToNow(new Date(notification.created_at), { addSuffix: true })}
                  {!notification.is_read && <span className="ml-2 inline-block h-2 w-2 rounded-full bg-primary-600" aria-label="Unread" />}
                </p>
              </div>
              <div className="flex items-center gap-1 shrink-0">
                {!notification.is_read && (
                  <button
                    onClick={() => handleMarkRead(notification)}
                    className="p-2 text-gray-500 hover:text-primary-700 hover:bg-primary-50 rounded-lg transition-colors"
                    aria-label="Mark as read"
                  >
                    <Eye className="w-4 h-4" />
                  </button>
                )}
                <button
                  onClick={() => handleDelete(notification)}
                  className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors"
                  aria-label="Delete notification"
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            </div>
          ))
        ) : (
          <div className="p-10 text-center text-gray-500">
            <Bell className="w-10 h-10 mx-auto mb-3 text-gray-300" />
            <p>{unreadOnly ? 'No unread notifications' : 'No notifications yet'}</p>
          </div>
        )}
      </div>

      {total > limit && (
        <div className="flex items-center justify-between">
          <p className="text-sm text-gray-500">
            Showing {((page - 1) * limit) + 1} to {Math.min(page * limit, total)} of {total} notifications
          </p>
          <div className="flex space-x-2">
            <button onClick={() => setPage(page - 1)} disabled={page === 1} className="btn btn-outline btn-sm">Previous</button>
            <button onClick={() => setPage(page + 1)} disabled={page * limit >= total} className="btn btn-outline btn-sm">Next</button>
          </div>
        </div>
      )}
    </div>
  )
}
