import { useState, useEffect } from 'react'
import {
  Search, Plus, Edit, Trash2, Loader2,
  Shield, UserCheck, UserX, X
} from 'lucide-react'
import api from '../services/api'
import { format } from 'date-fns'
import Avatar from '../components/Avatar'

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || fallback
}

export default function Users() {
  const [users, setUsers] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [showModal, setShowModal] = useState(false)
  const [editingUser, setEditingUser] = useState(null)
  const [formData, setFormData] = useState({
    username: '',
    email: '',
    password: '',
    full_name: '',
    role_id: '',
    employee_id: '',
    is_active: true,
  })
  const [roles, setRoles] = useState([])
  const [submitting, setSubmitting] = useState(false)
  const [rolePermissions, setRolePermissions] = useState({})
  const [showRoleModal, setShowRoleModal] = useState(false)
  const [selectedRole, setSelectedRole] = useState(null)

  const limit = 10

  const fetchUsers = async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      })
      if (search) params.append('search', search)
      const response = await api.get(`/users?${params}`)
      setUsers(response.data.data || [])
      setTotal(response.data.meta?.total || 0)
    } catch (err) {
      setError('Failed to load users')
    } finally {
      setLoading(false)
    }
  }

  const fetchRoles = async () => {
    try {
      const response = await api.get('/users/roles')
      setRoles(response.data.data || [])
    } catch (err) {
      console.error('Failed to load roles')
    }
  }

  const fetchPermissions = async () => {
    try {
      const response = await api.get('/users/permissions')
      const perms = response.data.data || []
      const grouped = {}
      perms.forEach(p => {
        if (!grouped[p.category]) grouped[p.category] = []
        grouped[p.category].push(p)
      })
      setRolePermissions(grouped)
    } catch (err) {
      console.error('Failed to load permissions')
    }
  }

  useEffect(() => {
    fetchUsers()
    fetchRoles()
  }, [page, search])

  useEffect(() => {
    fetchPermissions()
  }, [])

  const handleSearch = (e) => {
    setSearch(e.target.value)
    setPage(1)
  }

  const openCreateModal = () => {
    setError('')
    setEditingUser(null)
    setFormData({
      username: '',
      email: '',
      password: '',
      full_name: '',
      role_id: '',
      employee_id: '',
      is_active: true,
    })
    setShowModal(true)
  }

  const openEditModal = (user) => {
    setError('')
    setEditingUser(user)
    setFormData({
      username: user.username,
      email: user.email,
      password: '',
      full_name: user.full_name,
      role_id: user.role_id.toString(),
      employee_id: user.employee?.id?.toString() || '',
      is_active: user.is_active,
    })
    setShowModal(true)
  }

  const closeModal = () => {
    setShowModal(false)
    setEditingUser(null)
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSubmitting(true)
    try {
      const data = { ...formData }
      if (!data.password) delete data.password
      if (!data.employee_id) delete data.employee_id
      data.role_id = parseInt(data.role_id)
      if (data.employee_id) data.employee_id = parseInt(data.employee_id)

      if (editingUser) {
        await api.put(`/users/${editingUser.id}`, data)
      } else {
        await api.post('/users', data)
      }
      closeModal()
      fetchUsers()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to save user'))
    } finally {
      setSubmitting(false)
    }
  }

  const handleStatusChange = async (user, newStatus) => {
    try {
      await api.patch(`/users/${user.id}/status`, { is_active: newStatus })
      fetchUsers()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to update user status'))
    }
  }

  const handleDelete = async (user) => {
    if (!window.confirm(`Are you sure you want to delete ${user.username}?`)) return
    try {
      await api.delete(`/users/${user.id}`)
      fetchUsers()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to delete user'))
    }
  }

  const openRoleModal = (user) => {
    const role = roles.find((r) => r.id === user.role_id) || {
      id: user.role_id,
      name: user.role_name,
      permissions: [],
    }
    setSelectedRole({ ...role, permissions: role.permissions || [] })
    setShowRoleModal(true)
  }

  const handlePermissionChange = async (permissionId, checked) => {
    if (!selectedRole) return
    const newPerms = (selectedRole.permissions || []).map(p => p.id)
    if (checked) {
      if (!newPerms.includes(permissionId)) newPerms.push(permissionId)
    } else {
      const idx = newPerms.indexOf(permissionId)
      if (idx > -1) newPerms.splice(idx, 1)
    }
    try {
      await api.put(`/roles/${selectedRole.id}/permissions`, { permission_ids: newPerms })
      const response = await api.get('/users/roles')
      const freshRoles = response.data.data || []
      setRoles(freshRoles)
      const fresh = freshRoles.find(r => r.id === selectedRole.id)
      if (fresh) setSelectedRole({ ...fresh, permissions: fresh.permissions || [] })
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to update permissions'))
    }
  }

  const getStatusBadge = (isActive) => (
    <span className={`badge ${isActive ? 'badge-success' : 'badge-danger'}`}>
      {isActive ? 'Active' : 'Inactive'}
    </span>
  )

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
          <h1 className="text-2xl font-bold text-gray-900">User Management</h1>
          <p className="text-gray-500">Manage system users and their roles</p>
        </div>
        <button onClick={openCreateModal} className="btn btn-primary">
          <Plus className="w-4 h-4 mr-2" />
          Add User
        </button>
      </div>

      {error && (
        <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
          {error}
        </div>
      )}

      <div className="card">
        <div className="p-4 border-b border-gray-100">
          <div className="relative max-w-md">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
            <input
              type="text"
              placeholder="Search users..."
              value={search}
              onChange={handleSearch}
              className="input pl-10"
            />
          </div>
        </div>

        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>User</th>
                <th>Role</th>
                <th>Status</th>
                <th>Last Login</th>
                <th className="text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {users.length > 0 ? (
                users.map((user) => (
                  <tr key={user.id}>
                     <td>
                       <div className="flex items-center">
                         <Avatar user={user} className="h-8 w-8 mr-3" />
                         <div>
                           <p className="font-medium text-gray-900">{user.full_name}</p>
                           <p className="text-sm text-gray-500">{user.username} • {user.email}</p>
                         </div>
                       </div>
                     </td>
                    <td>
                      <span className="badge badge-info">{user.role_name}</span>
                    </td>
                    <td>{getStatusBadge(user.is_active)}</td>
                    <td className="text-sm text-gray-500">
                      {user.last_login ? format(new Date(user.last_login), 'MMM d, yyyy HH:mm') : 'Never'}
                    </td>
                    <td className="text-right">
                      <div className="flex items-center justify-end space-x-2">
                        <button
                          onClick={() => openRoleModal(user)}
                          className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg transition-colors"
                          aria-label="Role permissions"
                          title="Role permissions"
                        >
                          <Shield className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => openEditModal(user)}
                          className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg transition-colors"
                          aria-label="Edit user"
                        >
                          <Edit className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => handleStatusChange(user, !user.is_active)}
                          className={`p-2 rounded-lg transition-colors ${
                            user.is_active
                              ? 'text-gray-500 hover:text-red-600 hover:bg-red-50'
                              : 'text-gray-500 hover:text-green-600 hover:bg-green-50'
                          }`}
                          aria-label={user.is_active ? 'Deactivate' : 'Activate'}
                        >
                          {user.is_active ? <UserX className="w-4 h-4" /> : <UserCheck className="w-4 h-4" />}
                        </button>
                        <button
                          onClick={() => handleDelete(user)}
                          className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors"
                          aria-label="Delete user"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={5} className="text-center py-8 text-gray-500">No users found</td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        {total > limit && (
          <div className="p-4 border-t border-gray-100 flex items-center justify-between">
            <p className="text-sm text-gray-500">
              Showing {((page - 1) * limit) + 1} to {Math.min(page * limit, total)} of {total} users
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

      {showModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" onClick={closeModal}>
          <div className="card max-h-[90vh] w-full max-w-lg overflow-y-auto" onClick={(e) => e.stopPropagation()}>
            <div className="flex items-center justify-between border-b border-gray-100 p-4">
              <h2 className="text-lg font-semibold text-gray-900">
                {editingUser ? 'Edit User' : 'Add User'}
              </h2>
              <button
                type="button"
                onClick={closeModal}
                className="rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-gray-100"
                aria-label="Close"
              >
                <X className="w-5 h-5" />
              </button>
            </div>
            <form onSubmit={handleSubmit} className="space-y-4 p-4">
              {error && (
                <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
                  {error}
                </div>
              )}
              <div>
                <label htmlFor="user-full-name" className="label">Full Name</label>
                <input
                  id="user-full-name"
                  type="text"
                  value={formData.full_name}
                  onChange={(e) => setFormData({ ...formData, full_name: e.target.value })}
                  className="input"
                  required
                />
              </div>
              <div>
                <label htmlFor="user-username" className="label">Username</label>
                <input
                  id="user-username"
                  type="text"
                  value={formData.username}
                  onChange={(e) => setFormData({ ...formData, username: e.target.value })}
                  className="input"
                  required
                />
              </div>
              <div>
                <label htmlFor="user-email" className="label">Email Address</label>
                <input
                  id="user-email"
                  type="email"
                  value={formData.email}
                  onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                  className="input"
                  required
                />
              </div>
              {!editingUser && (
                <div>
                  <label htmlFor="user-password" className="label">Password</label>
                  <input
                    id="user-password"
                    type="password"
                    value={formData.password}
                    onChange={(e) => setFormData({ ...formData, password: e.target.value })}
                    className="input"
                    required
                    minLength={6}
                    autoComplete="new-password"
                  />
                </div>
              )}
              <div>
                <label htmlFor="user-role" className="label">Role</label>
                <select
                  id="user-role"
                  value={formData.role_id}
                  onChange={(e) => setFormData({ ...formData, role_id: e.target.value })}
                  className="input"
                  required
                >
                  <option value="">Select a role</option>
                  {roles.map((role) => (
                    <option key={role.id} value={role.id}>{role.name}</option>
                  ))}
                </select>
              </div>
              <div>
                <label htmlFor="user-status" className="label">Status</label>
                <select
                  id="user-status"
                  value={String(formData.is_active)}
                  onChange={(e) => setFormData({ ...formData, is_active: e.target.value === 'true' })}
                  className="input"
                >
                  <option value="true">Active</option>
                  <option value="false">Inactive</option>
                </select>
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button type="button" onClick={closeModal} className="btn btn-outline">
                  Cancel
                </button>
                <button type="submit" disabled={submitting} className="btn btn-primary">
                  {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  {editingUser ? 'Update User' : 'Create User'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {showRoleModal && selectedRole && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" onClick={() => setShowRoleModal(false)}>
          <div className="card max-h-[90vh] w-full max-w-2xl overflow-y-auto" onClick={(e) => e.stopPropagation()}>
            <div className="flex items-center justify-between border-b border-gray-100 p-4">
              <h2 className="text-lg font-semibold text-gray-900">
                {selectedRole.name} Permissions
              </h2>
              <button
                type="button"
                onClick={() => setShowRoleModal(false)}
                className="rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-gray-100"
                aria-label="Close"
              >
                <X className="w-5 h-5" />
              </button>
            </div>
            <div className="space-y-5 p-4">
              {selectedRole.name === 'SUPER_ADMIN' && (
                <p className="text-sm text-gray-500">
                  Super Administrator permissions cannot be modified.
                </p>
              )}
              {Object.entries(rolePermissions).map(([category, perms]) => (
                <div key={category}>
                  <h3 className="mb-2 text-xs font-medium uppercase tracking-wider text-gray-500">
                    {category}
                  </h3>
                  <div className="grid grid-cols-1 gap-x-6 gap-y-2 sm:grid-cols-2">
                    {perms.map((perm) => (
                      <label key={perm.id} className="flex items-start gap-2 text-sm text-gray-700">
                        <input
                          type="checkbox"
                          className="mt-0.5 h-4 w-4 shrink-0 accent-primary-700"
                          checked={(selectedRole.permissions || []).some((p) => p.id === perm.id)}
                          disabled={selectedRole.name === 'SUPER_ADMIN'}
                          onChange={(e) => handlePermissionChange(perm.id, e.target.checked)}
                        />
                        <span>
                          {perm.description || perm.name}
                          <span className="block text-xs text-gray-400">{perm.name}</span>
                        </span>
                      </label>
                    ))}
                  </div>
                </div>
              ))}
            </div>
            <div className="flex justify-end border-t border-gray-100 p-4">
              <button type="button" onClick={() => setShowRoleModal(false)} className="btn btn-outline">
                Close
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}