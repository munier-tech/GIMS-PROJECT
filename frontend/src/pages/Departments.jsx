import { useState, useEffect } from 'react'
import {
  Search, Plus, Edit, Trash2, Loader2, X
} from 'lucide-react'
import api from '../services/api'
import { format } from 'date-fns'

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || fallback
}

export default function Departments() {
  const [departments, setDepartments] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [showModal, setShowModal] = useState(false)
  const [editingDept, setEditingDept] = useState(null)
  const [formData, setFormData] = useState({
    name: '',
    code: '',
    description: '',
    head_id: '',
    status: 'active',
  })
  const [employees, setEmployees] = useState([])
  const [headUsers, setHeadUsers] = useState([])
  const [submitting, setSubmitting] = useState(false)

  const limit = 10

  const fetchDepartments = async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      })
      if (search) params.append('search', search)
      const response = await api.get(`/departments?${params}`)
      setDepartments(response.data.data || [])
      setTotal(response.data.meta?.total || 0)
    } catch (err) {
      setError('Failed to load departments')
    } finally {
      setLoading(false)
    }
  }

  const fetchEmployees = async () => {
    try {
      const response = await api.get('/employees?limit=100')
      setEmployees(response.data.data || [])
    } catch (err) {
      console.error('Failed to load employees')
    }
  }

  const fetchHeadUsers = async () => {
    try {
      const response = await api.get('/users?limit=100')
      setHeadUsers((response.data.data || []).filter(u => u.role_name === 'DEPARTMENT_HEAD'))
    } catch (err) {
      console.error('Failed to load department head users')
    }
  }

  useEffect(() => {
    fetchDepartments()
    fetchEmployees()
    fetchHeadUsers()
  }, [page, search])

  const handleSearch = (e) => {
    setSearch(e.target.value)
    setPage(1)
  }

  const openCreateModal = () => {
    setError('')
    setEditingDept(null)
    setFormData({
      name: '',
      code: '',
      description: '',
      head_id: '',
      status: 'active',
    })
    setShowModal(true)
  }

  const openEditModal = (dept) => {
    setError('')
    setEditingDept(dept)
    setFormData({
      name: dept.name,
      code: dept.code,
      description: dept.description || '',
      head_id: dept.head_id ? `emp:${dept.head_id}` : '',
      status: dept.status,
    })
    setShowModal(true)
  }

  const closeModal = () => {
    setShowModal(false)
    setEditingDept(null)
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSubmitting(true)
    try {
      const data = { ...formData }
      if (!data.head_id) {
        delete data.head_id
      } else if (data.head_id.startsWith('emp:')) {
        data.head_id = parseInt(data.head_id.slice(4))
      } else if (data.head_id.startsWith('user:')) {
        data.head_user_id = parseInt(data.head_id.slice(5))
        delete data.head_id
      }

      if (editingDept) {
        await api.put(`/departments/${editingDept.id}`, data)
      } else {
        await api.post('/departments', data)
      }
      closeModal()
      fetchDepartments()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to save department'))
    } finally {
      setSubmitting(false)
    }
  }

  const handleDelete = async (dept) => {
    if (!window.confirm(`Are you sure you want to delete ${dept.name}?`)) return
    try {
      await api.delete(`/departments/${dept.id}`)
      fetchDepartments()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to delete department'))
    }
  }

  const getStatusBadge = (status) => (
    <span className={`badge ${status === 'active' ? 'badge-success' : 'badge-danger'}`}>
      {status.charAt(0).toUpperCase() + status.slice(1)}
    </span>
  )

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-primary-600" />
      </div>
    )
  }

  const linkedUserIDs = new Set(employees.map((emp) => emp.user_id).filter(Boolean))
  const eligibleEmployees = editingDept
    ? employees.filter((emp) => emp.department_id === editingDept.id)
    : employees.filter((emp) => !emp.department_id)
  const unlinkedHeadUsers = headUsers.filter((user) => !linkedUserIDs.has(user.id))

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Department Management</h1>
          <p className="text-gray-500">Manage organizational departments</p>
        </div>
        <button onClick={openCreateModal} className="btn btn-primary">
          <Plus className="w-4 h-4 mr-2" />
          Add Department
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
              placeholder="Search departments..."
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
                <th>Department</th>
                <th>Code</th>
                <th>Head</th>
                <th>Employees</th>
                <th>Status</th>
                <th className="text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {departments.length > 0 ? (
                departments.map((dept) => (
                  <tr key={dept.id}>
                    <td>
                      <div>
                        <p className="font-medium text-gray-900">{dept.name}</p>
                        {dept.description && <p className="text-sm text-gray-500 truncate max-w-xs">{dept.description}</p>}
                      </div>
                    </td>
                    <td>
                      <span className="font-mono text-sm bg-gray-100 px-2 py-0.5 rounded">{dept.code}</span>
                    </td>
                    <td>
                      {dept.head ? (
                        <div className="flex items-center">
                          <div className="w-6 h-6 bg-primary-100 rounded-full flex items-center justify-center mr-2">
                            <span className="text-primary-700 font-medium text-xs">
                              {dept.head.full_name?.charAt(0) || 'U'}
                            </span>
                          </div>
                          <span className="text-sm text-gray-900">{dept.head.full_name}</span>
                        </div>
                      ) : (
                        <span className="text-gray-400 text-sm">Not assigned</span>
                      )}
                    </td>
                    <td className="text-sm text-gray-600">{dept.employee_count || 0}</td>
                    <td>{getStatusBadge(dept.status)}</td>
                    <td className="text-right">
                      <div className="flex items-center justify-end space-x-2">
                        <button
                          onClick={() => openEditModal(dept)}
                          className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg transition-colors"
                          aria-label="Edit department"
                        >
                          <Edit className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => handleDelete(dept)}
                          className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors"
                          aria-label="Delete department"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={6} className="text-center py-8 text-gray-500">No departments found</td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        {total > limit && (
          <div className="p-4 border-t border-gray-100 flex items-center justify-between">
            <p className="text-sm text-gray-500">
              Showing {((page - 1) * limit) + 1} to {Math.min(page * limit, total)} of {total} departments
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
                {editingDept ? 'Edit Department' : 'Add Department'}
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
                <label htmlFor="dept-name" className="label">Department Name</label>
                <input
                  id="dept-name"
                  type="text"
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  className="input"
                  required
                />
              </div>
              <div>
                <label htmlFor="dept-code" className="label">Code</label>
                <input
                  id="dept-code"
                  type="text"
                  value={formData.code}
                  onChange={(e) => setFormData({ ...formData, code: e.target.value })}
                  className="input"
                  required
                />
              </div>
              <div>
                <label htmlFor="dept-description" className="label">Description</label>
                <textarea
                  id="dept-description"
                  value={formData.description}
                  onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                  className="input"
                  rows={3}
                />
              </div>
              <div>
                <label htmlFor="dept-head" className="label">Department Head</label>
                <select
                  id="dept-head"
                  value={formData.head_id}
                  onChange={(e) => setFormData({ ...formData, head_id: e.target.value })}
                  className="input"
                >
                  <option value="">Not assigned</option>
                  {eligibleEmployees.map((emp) => (
                    <option key={`emp-${emp.id}`} value={`emp:${emp.id}`}>
                      {emp.full_name}{emp.user?.username ? ` (${emp.user.username})` : ''}
                    </option>
                  ))}
                  {unlinkedHeadUsers.map((user) => (
                    <option key={`user-${user.id}`} value={`user:${user.id}`}>
                      {user.full_name} ({user.username})
                    </option>
                  ))}
                </select>
                <p className="mt-1 text-xs text-gray-500">
                  The department head must be an employee. Choosing a department-head user who has no employee record yet creates one linked to their account automatically.
                </p>
              </div>
              <div>
                <label htmlFor="dept-status" className="label">Status</label>
                <select
                  id="dept-status"
                  value={formData.status}
                  onChange={(e) => setFormData({ ...formData, status: e.target.value })}
                  className="input"
                >
                  <option value="active">Active</option>
                  <option value="inactive">Inactive</option>
                </select>
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button type="button" onClick={closeModal} className="btn btn-outline">
                  Cancel
                </button>
                <button type="submit" disabled={submitting} className="btn btn-primary">
                  {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  {editingDept ? 'Update Department' : 'Create Department'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}