import { useState, useEffect } from 'react'
import { 
  Search, Loader2, Filter, Download, ChevronDown
} from 'lucide-react'
import api from '../services/api'
import { format } from 'date-fns'

const actionColors = {
  CREATE: 'badge-success',
  UPDATE: 'badge-info',
  DELETE: 'badge-danger',
  LOGIN: 'badge-purple',
  LOGOUT: 'badge-gray',
  ACTIVATE: 'badge-success',
  DEACTIVATE: 'badge-warning',
  ASSIGN_ROLE: 'badge-indigo',
  CHANGE_PASSWORD: 'badge-yellow',
}

const entityIcons = {
  user: 'User',
  employee: 'Users',
  department: 'Building',
  record: 'FileText',
  role: 'Shield',
  activity_log: 'Activity',
}

export default function ActivityLogs() {
  const [logs, setLogs] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [filterAction, setFilterAction] = useState('')
  const [filterEntity, setFilterEntity] = useState('')
  const [showFilters, setShowFilters] = useState(false)

  const limit = 15

  const fetchLogs = async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      })
      if (search) params.append('search', search)
      if (filterAction) params.append('action', filterAction)
      if (filterEntity) params.append('entity_type', filterEntity)
      const response = await api.get(`/activity-logs?${params}`)
      setLogs(response.data.data || [])
      setTotal(response.data.meta?.total || 0)
    } catch (err) {
      setError('Failed to load activity logs')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchLogs()
  }, [page, search, filterAction, filterEntity])

  const handleSearch = (e) => {
    setSearch(e.target.value)
    setPage(1)
  }

  const getActionBadge = (action) => {
    const color = actionColors[action] || 'badge-gray'
    return <span className={`badge ${color}`}>{action}</span>
  }

  const getEntityLabel = (entity) => {
    const labels = {
      user: 'User',
      employee: 'Employee',
      department: 'Department',
      record: 'Record',
      role: 'Role',
      activity_log: 'Activity Log',
    }
    return labels[entity] || entity
  }

  if (loading) {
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
          <h1 className="text-2xl font-bold text-gray-900">Activity Logs</h1>
          <p className="text-gray-500">Track system activities and audit trail</p>
        </div>
        <button
          onClick={() => setShowFilters(!showFilters)}
          className="btn btn-outline"
        >
          <Filter className="w-4 h-4 mr-2" />
          Filters
        </button>
      </div>

      {error && (
        <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
          {error}
        </div>
      )}

      <div className="card">
        <div className="p-4 border-b border-gray-100">
          <div className="relative max-w-md mb-4">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
            <input
              type="text"
              placeholder="Search activities..."
              value={search}
              onChange={handleSearch}
              className="input pl-10"
            />
          </div>

          {showFilters && (
            <div className="flex flex-col sm:flex-row gap-4">
              <select
                value={filterAction}
                onChange={(e) => { setFilterAction(e.target.value); setPage(1); }}
                className="input"
              >
                <option value="">All Actions</option>
                <option value="CREATE">Create</option>
                <option value="UPDATE">Update</option>
                <option value="DELETE">Delete</option>
                <option value="LOGIN">Login</option>
                <option value="LOGOUT">Logout</option>
                <option value="ACTIVATE">Activate</option>
                <option value="DEACTIVATE">Deactivate</option>
                <option value="ASSIGN_ROLE">Assign Role</option>
                <option value="CHANGE_PASSWORD">Change Password</option>
              </select>
              <select
                value={filterEntity}
                onChange={(e) => { setFilterEntity(e.target.value); setPage(1); }}
                className="input"
              >
                <option value="">All Entities</option>
                <option value="user">User</option>
                <option value="employee">Employee</option>
                <option value="department">Department</option>
                <option value="record">Record</option>
                <option value="role">Role</option>
              </select>
            </div>
          )}
        </div>

        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>User</th>
                <th>Action</th>
                <th>Entity</th>
                <th>Description</th>
                <th>IP Address</th>
                <th>Time</th>
              </tr>
            </thead>
            <tbody>
              {logs.length > 0 ? (
                logs.map((log) => (
                  <tr key={log.id}>
                    <td>
                      <div className="flex items-center">
                        <div className="w-7 h-7 bg-primary-100 rounded-full flex items-center justify-center mr-2">
                          <span className="text-primary-700 font-medium text-xs">
                            {log.user?.full_name?.charAt(0) || 'U'}
                          </span>
                        </div>
                        <div>
                          <p className="font-medium text-gray-900 text-sm">{log.user?.full_name || 'System'}</p>
                          <p className="text-xs text-gray-500">{log.user?.username || ''}</p>
                        </div>
                      </div>
                    </td>
                    <td>{getActionBadge(log.action)}</td>
                    <td>
                      <span className="badge badge-gray">{getEntityLabel(log.entity_type)}</span>
                    </td>
                    <td className="text-sm text-gray-600 max-w-md truncate">{log.description}</td>
                    <td className="text-sm text-gray-500 font-mono">{log.ip_address || 'N/A'}</td>
                    <td className="text-sm text-gray-500 whitespace-nowrap">
                      {format(new Date(log.created_at), 'MMM d, yyyy HH:mm:ss')}
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={6} className="text-center py-8 text-gray-500">No activity logs found</td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        {total > limit && (
          <div className="p-4 border-t border-gray-100 flex items-center justify-between">
            <p className="text-sm text-gray-500">
              Showing {((page - 1) * limit) + 1} to {Math.min(page * limit, total)} of {total} logs
            </p>
            <div className="flex space-x-2">
              <button
                onClick={() => setPage(page - 1)}
                disabled={page === 1}
                className="btn btn-outline btn-sm"
              >
                Previous
              </button>
              <button
                onClick={() => setPage(page + 1)}
                disabled={page * limit >= total}
                className="btn btn-outline btn-sm"
              >
                Next
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}