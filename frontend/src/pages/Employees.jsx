import { useState, useEffect } from 'react'
import {
  Search, Plus, Edit, Trash2, Loader2,
  UserCheck, UserX, X
} from 'lucide-react'
import api from '../services/api'
import { format } from 'date-fns'

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || fallback
}

export default function Employees() {
  const [employees, setEmployees] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [departments, setDepartments] = useState([])
  const [filterDept, setFilterDept] = useState('')
  const [filterStatus, setFilterStatus] = useState('')
  const [showModal, setShowModal] = useState(false)
  const [editingEmp, setEditingEmp] = useState(null)
  const [formData, setFormData] = useState({
    employee_id: '',
    full_name: '',
    email: '',
    phone: '',
    gender: '',
    address: '',
    job_title: '',
    department_id: '',
    employment_type: 'full_time',
    employment_date: '',
    status: 'active',
    user_id: '',
  })
  const [users, setUsers] = useState([])
  const [submitting, setSubmitting] = useState(false)

  const limit = 10

  const fetchEmployees = async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      })
      if (search) params.append('search', search)
      if (filterDept) params.append('department_id', filterDept)
      if (filterStatus) params.append('status', filterStatus)
      const response = await api.get(`/employees?${params}`)
      setEmployees(response.data.data || [])
      setTotal(response.data.meta?.total || 0)
    } catch (err) {
      setError('Failed to load employees')
    } finally {
      setLoading(false)
    }
  }

  const fetchDepartments = async () => {
    try {
      const response = await api.get('/departments/simple')
      setDepartments(response.data.data || [])
    } catch (err) {
      console.error('Failed to load departments')
    }
  }

  const fetchUsers = async () => {
    try {
      const response = await api.get('/users?limit=100')
      setUsers((response.data.data || []).filter(u => !u.employee))
    } catch (err) {
      console.error('Failed to load users')
    }
  }

  useEffect(() => {
    fetchEmployees()
    fetchDepartments()
    fetchUsers()
  }, [page, search, filterDept, filterStatus])

  const handleSearch = (e) => {
    setSearch(e.target.value)
    setPage(1)
  }

  const openCreateModal = () => {
    setError('')
    setEditingEmp(null)
    setFormData({
      employee_id: '',
      full_name: '',
      email: '',
      phone: '',
      gender: '',
      address: '',
      job_title: '',
      department_id: '',
      employment_type: 'full_time',
      employment_date: '',
      status: 'active',
      user_id: '',
    })
    setShowModal(true)
  }

  const openEditModal = (emp) => {
    setError('')
    setEditingEmp(emp)
    setFormData({
      employee_id: emp.employee_id,
      full_name: emp.full_name,
      email: emp.email || '',
      phone: emp.phone || '',
      gender: emp.gender || '',
      address: emp.address || '',
      job_title: emp.job_title || '',
      department_id: emp.department_id?.toString() || '',
      employment_type: emp.employment_type,
      employment_date: emp.employment_date ? emp.employment_date.split('T')[0] : '',
      status: emp.status,
      user_id: emp.user_id?.toString() || '',
    })
    setShowModal(true)
  }

  const closeModal = () => {
    setShowModal(false)
    setEditingEmp(null)
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSubmitting(true)
    try {
      const data = { ...formData }
      Object.keys(data).forEach(key => {
        if (data[key] === '') delete data[key]
      })
      if (data.department_id) data.department_id = parseInt(data.department_id)
      if (data.user_id) data.user_id = parseInt(data.user_id)
      if (data.employment_date) data.employment_date = new Date(data.employment_date).toISOString()

      if (editingEmp) {
        await api.put(`/employees/${editingEmp.id}`, data)
      } else {
        await api.post('/employees', data)
      }
      closeModal()
      fetchEmployees()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to save employee'))
    } finally {
      setSubmitting(false)
    }
  }

  const handleStatusChange = async (emp, newStatus) => {
    try {
      await api.patch(`/employees/${emp.id}/status`, { status: newStatus })
      fetchEmployees()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to update employee status'))
    }
  }

  const handleDelete = async (emp) => {
    if (!window.confirm(`Are you sure you want to delete ${emp.full_name}?`)) return
    try {
      await api.delete(`/employees/${emp.id}`)
      fetchEmployees()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to delete employee'))
    }
  }

  const getStatusBadge = (status) => {
    const badges = {
      active: 'badge-success',
      inactive: 'badge-danger',
      archived: 'badge-gray',
    }
    return (
      <span className={`badge ${badges[status] || 'badge-gray'}`}>
        {status.charAt(0).toUpperCase() + status.slice(1)}
      </span>
    )
  }

  const employmentTypes = [
    { value: 'full_time', label: 'Full Time' },
    { value: 'part_time', label: 'Part Time' },
    { value: 'contract', label: 'Contract' },
    { value: 'temporary', label: 'Temporary' },
    { value: 'internship', label: 'Internship' },
  ]

  const genders = [
    { value: 'male', label: 'Male' },
    { value: 'female', label: 'Female' },
    { value: 'other', label: 'Other' },
  ]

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
          <h1 className="text-2xl font-bold text-gray-900">Employee Management</h1>
          <p className="text-gray-500">Manage employee records and information</p>
        </div>
        <button onClick={openCreateModal} className="btn btn-primary">
          <Plus className="w-4 h-4 mr-2" />
          Add Employee
        </button>
      </div>

      {error && (
        <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
          {error}
        </div>
      )}

      <div className="card">
        <div className="p-4 border-b border-gray-100">
          <div className="flex flex-col sm:flex-row gap-4">
            <div className="relative flex-1 max-w-md">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
              <input
                type="text"
                placeholder="Search employees..."
                value={search}
                onChange={handleSearch}
                className="input pl-10"
              />
            </div>
            <select
              value={filterDept}
              onChange={(e) => { setFilterDept(e.target.value); setPage(1); }}
              className="input"
            >
              <option value="">All Departments</option>
              {departments.map(d => <option key={d.id} value={d.id}>{d.name}</option>)}
            </select>
            <select
              value={filterStatus}
              onChange={(e) => { setFilterStatus(e.target.value); setPage(1); }}
              className="input"
            >
              <option value="">All Status</option>
              <option value="active">Active</option>
              <option value="inactive">Inactive</option>
              <option value="archived">Archived</option>
            </select>
          </div>
        </div>

        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>Employee</th>
                <th>Department</th>
                <th>Job Title</th>
                <th>Type</th>
                <th>Status</th>
                <th className="text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {employees.length > 0 ? (
                employees.map((emp) => (
                  <tr key={emp.id}>
                    <td>
                      <div className="flex items-center">
                        <div className="w-8 h-8 bg-primary-100 rounded-full flex items-center justify-center mr-3">
                          <span className="text-primary-700 font-medium text-sm">
                            {emp.full_name?.charAt(0) || 'E'}
                          </span>
                        </div>
                        <div>
                          <p className="font-medium text-gray-900">{emp.full_name}</p>
                          <p className="text-sm text-gray-500">{emp.employee_id} • {emp.email || 'No email'}</p>
                        </div>
                      </div>
                    </td>
                    <td className="text-sm text-gray-600">{emp.department?.name || 'N/A'}</td>
                    <td className="text-sm text-gray-600">{emp.job_title || 'N/A'}</td>
                    <td>
                      <span className="badge badge-info">{emp.employment_type?.replace('_', ' ')}</span>
                    </td>
                    <td>{getStatusBadge(emp.status)}</td>
                    <td className="text-right">
                      <div className="flex items-center justify-end space-x-2">
                        <button
                          onClick={() => openEditModal(emp)}
                          className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg transition-colors"
                          aria-label="Edit employee"
                        >
                          <Edit className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => handleStatusChange(emp, emp.status === 'active' ? 'inactive' : 'active')}
                          className={`p-2 rounded-lg transition-colors ${
                            emp.status === 'active'
                              ? 'text-gray-500 hover:text-red-600 hover:bg-red-50'
                              : 'text-gray-500 hover:text-green-600 hover:bg-green-50'
                          }`}
                          aria-label={emp.status === 'active' ? 'Deactivate' : 'Activate'}
                        >
                          {emp.status === 'active' ? <UserX className="w-4 h-4" /> : <UserCheck className="w-4 h-4" />}
                        </button>
                        <button
                          onClick={() => handleDelete(emp)}
                          className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors"
                          aria-label="Delete employee"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={6} className="text-center py-8 text-gray-500">No employees found</td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        {total > limit && (
          <div className="p-4 border-t border-gray-100 flex items-center justify-between">
            <p className="text-sm text-gray-500">
              Showing {((page - 1) * limit) + 1} to {Math.min(page * limit, total)} of {total} employees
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
          <div className="card max-h-[90vh] w-full max-w-2xl overflow-y-auto" onClick={(e) => e.stopPropagation()}>
            <div className="flex items-center justify-between border-b border-gray-100 p-4">
              <h2 className="text-lg font-semibold text-gray-900">
                {editingEmp ? 'Edit Employee' : 'Add Employee'}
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
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="emp-code" className="label">Employee ID</label>
                  <input
                    id="emp-code"
                    type="text"
                    value={formData.employee_id}
                    onChange={(e) => setFormData({ ...formData, employee_id: e.target.value })}
                    className="input"
                    required
                  />
                </div>
                <div>
                  <label htmlFor="emp-name" className="label">Full Name</label>
                  <input
                    id="emp-name"
                    type="text"
                    value={formData.full_name}
                    onChange={(e) => setFormData({ ...formData, full_name: e.target.value })}
                    className="input"
                    required
                  />
                </div>
                <div>
                  <label htmlFor="emp-email" className="label">Email Address</label>
                  <input
                    id="emp-email"
                    type="email"
                    value={formData.email}
                    onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                    className="input"
                  />
                </div>
                <div>
                  <label htmlFor="emp-phone" className="label">Phone</label>
                  <input
                    id="emp-phone"
                    type="text"
                    value={formData.phone}
                    onChange={(e) => setFormData({ ...formData, phone: e.target.value })}
                    className="input"
                  />
                </div>
                <div>
                  <label htmlFor="emp-gender" className="label">Gender</label>
                  <select
                    id="emp-gender"
                    value={formData.gender}
                    onChange={(e) => setFormData({ ...formData, gender: e.target.value })}
                    className="input"
                  >
                    <option value="">Select gender</option>
                    {genders.map((g) => (
                      <option key={g.value} value={g.value}>{g.label}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="emp-title" className="label">Job Title</label>
                  <input
                    id="emp-title"
                    type="text"
                    value={formData.job_title}
                    onChange={(e) => setFormData({ ...formData, job_title: e.target.value })}
                    className="input"
                  />
                </div>
                <div>
                  <label htmlFor="emp-department" className="label">Department</label>
                  <select
                    id="emp-department"
                    value={formData.department_id}
                    onChange={(e) => setFormData({ ...formData, department_id: e.target.value })}
                    className="input"
                    required
                  >
                    <option value="">Select a department</option>
                    {departments.map((d) => (
                      <option key={d.id} value={d.id}>{d.name}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="emp-type" className="label">Employment Type</label>
                  <select
                    id="emp-type"
                    value={formData.employment_type}
                    onChange={(e) => setFormData({ ...formData, employment_type: e.target.value })}
                    className="input"
                  >
                    {employmentTypes.map((t) => (
                      <option key={t.value} value={t.value}>{t.label}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="emp-date" className="label">Employment Date</label>
                  <input
                    id="emp-date"
                    type="date"
                    value={formData.employment_date}
                    onChange={(e) => setFormData({ ...formData, employment_date: e.target.value })}
                    className="input"
                  />
                </div>
                <div>
                  <label htmlFor="emp-status" className="label">Status</label>
                  <select
                    id="emp-status"
                    value={formData.status}
                    onChange={(e) => setFormData({ ...formData, status: e.target.value })}
                    className="input"
                  >
                    <option value="active">Active</option>
                    <option value="inactive">Inactive</option>
                    <option value="archived">Archived</option>
                  </select>
                </div>
              </div>
              <div>
                <label htmlFor="emp-address" className="label">Address</label>
                <textarea
                  id="emp-address"
                  value={formData.address}
                  onChange={(e) => setFormData({ ...formData, address: e.target.value })}
                  className="input"
                  rows={2}
                />
              </div>
              <div>
                <label htmlFor="emp-user" className="label">Linked System User</label>
                <select
                  id="emp-user"
                  value={formData.user_id}
                  onChange={(e) => setFormData({ ...formData, user_id: e.target.value })}
                  className="input"
                >
                  <option value="">Not linked</option>
                  {users.map((u) => (
                    <option key={u.id} value={u.id}>{u.full_name} ({u.email})</option>
                  ))}
                </select>
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button type="button" onClick={closeModal} className="btn btn-outline">
                  Cancel
                </button>
                <button type="submit" disabled={submitting} className="btn btn-primary">
                  {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  {editingEmp ? 'Update Employee' : 'Create Employee'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}