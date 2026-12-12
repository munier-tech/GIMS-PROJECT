import { useState, useEffect } from 'react'
import { Search, Plus, Edit, Trash2, Loader2, X, LogIn, LogOut } from 'lucide-react'
import api from '../services/api'
import { useAuth } from '../context/AuthContext'

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || err.response?.data?.error || fallback
}

const statusBadges = {
  present: 'badge-success',
  absent: 'badge-danger',
  late: 'badge-warning',
  leave: 'badge-info',
}

const todayStr = () => {
  const d = new Date()
  const m = `${d.getMonth() + 1}`.padStart(2, '0')
  const day = `${d.getDate()}`.padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

const toLocalInput = (value) => {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n) => `${n}`.padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export default function Attendance() {
  const { user } = useAuth()
  const isPrivileged = ['SUPER_ADMIN', 'ADMIN'].includes(user?.role_name)
  const [records, setRecords] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [modalError, setModalError] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [employees, setEmployees] = useState([])
  const [departments, setDepartments] = useState([])
  const [filterDept, setFilterDept] = useState('')
  const [filterStatus, setFilterStatus] = useState('')
  const [filterDate, setFilterDate] = useState('')
  const [summary, setSummary] = useState({})
  const [showModal, setShowModal] = useState(false)
  const [editing, setEditing] = useState(null)
  const [submitting, setSubmitting] = useState(false)
  const [busyId, setBusyId] = useState(null)
  const [formData, setFormData] = useState({
    employee_id: '', attendance_date: todayStr(), check_in: '', check_out: '', status: 'present', notes: '',
  })

  const limit = 10

  const fetchRecords = async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({ page: page.toString(), limit: limit.toString(), sort_by: 'attendance_date', sort_desc: 'true' })
      if (search) params.append('search', search)
      if (filterDept) params.append('department_id', filterDept)
      if (filterStatus) params.append('status', filterStatus)
      if (filterDate) params.append('date', filterDate)
      const response = await api.get(`/attendance?${params}`)
      setRecords(response.data.data || [])
      setTotal(response.data.meta?.total || 0)
    } catch {
      setError('Failed to load attendance')
    } finally {
      setLoading(false)
    }
  }

  const fetchSummary = async () => {
    try {
      const params = new URLSearchParams()
      if (filterDate) params.append('date', filterDate)
      else params.append('date_from', new Date(new Date().setDate(1)).toISOString().slice(0, 10))
      const response = await api.get(`/attendance/summary${params.toString() ? `?${params}` : ''}`)
      setSummary(response.data.data || {})
    } catch {
      setSummary({})
    }
  }

  const fetchLookups = async () => {
    try {
      const [empRes, deptRes] = await Promise.all([
        api.get('/employees?limit=100'),
        api.get('/departments/simple'),
      ])
      setEmployees(empRes.data.data || [])
      setDepartments(deptRes.data.data || [])
    } catch { /* lookups optional */ }
  }

  useEffect(() => { fetchRecords() }, [page, search, filterDept, filterStatus, filterDate])
  useEffect(() => { fetchSummary() }, [filterDate])
  useEffect(() => { fetchLookups() }, [])

  const openCreateModal = () => {
    setError(''); setModalError(''); setEditing(null)
    setFormData({ employee_id: '', attendance_date: todayStr(), check_in: '', check_out: '', status: 'present', notes: '' })
    setShowModal(true)
  }

  const openEditModal = (record) => {
    setError(''); setModalError(''); setEditing(record)
    setFormData({
      employee_id: record.employee_id?.toString() || '',
      attendance_date: record.attendance_date || todayStr(),
      check_in: toLocalInput(record.check_in),
      check_out: toLocalInput(record.check_out),
      status: record.status || 'present',
      notes: record.notes || '',
    })
    setShowModal(true)
  }

  const closeModal = () => {
    setShowModal(false); setEditing(null); setModalError('')
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSubmitting(true); setModalError('')
    try {
      if (editing) {
        const payload = { status: formData.status, notes: formData.notes }
        if (formData.attendance_date) payload.attendance_date = new Date(formData.attendance_date).toISOString()
        if (formData.check_in) payload.check_in = new Date(formData.check_in).toISOString()
        if (formData.check_out) payload.check_out = new Date(formData.check_out).toISOString()
        await api.put(`/attendance/${editing.id}`, payload)
      } else {
        const payload = {
          employee_id: parseInt(formData.employee_id, 10),
          attendance_date: new Date(formData.attendance_date).toISOString(),
          status: formData.status,
          notes: formData.notes,
        }
        if (formData.check_in) payload.check_in = new Date(formData.check_in).toISOString()
        if (formData.check_out) payload.check_out = new Date(formData.check_out).toISOString()
        await api.post('/attendance', payload)
      }
      closeModal()
      fetchRecords(); fetchSummary()
    } catch (err) {
      setModalError(getErrorMessage(err, 'Failed to save attendance'))
    } finally {
      setSubmitting(false)
    }
  }

  const handleCheck = async (kind, employeeId) => {
    setError('')
    setBusyId(`${kind}-${employeeId || 'me'}`)
    try {
      const body = employeeId ? { employee_id: employeeId } : {}
      if (kind === 'check-in') await api.post('/attendance/check-in', body)
      else await api.post('/attendance/check-out', body)
      fetchRecords(); fetchSummary()
    } catch (err) {
      setError(getErrorMessage(err, `Failed to ${kind === 'check-in' ? 'check in' : 'check out'}`))
    } finally {
      setBusyId(null)
    }
  }

  const handleDelete = async (record) => {
    if (!window.confirm('Delete this attendance record?')) return
    try {
      await api.delete(`/attendance/${record.id}`)
      fetchRecords(); fetchSummary()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to delete attendance'))
    }
  }

  if (loading && records.length === 0) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-primary-600" />
      </div>
    )
  }

  const statusBadge = (status) => (
    <span className={`badge ${statusBadges[status] || 'badge-gray'}`}>
      {status ? status.charAt(0).toUpperCase() + status.slice(1) : 'N/A'}
    </span>
  )

  const fmtTime = (value) => (value ? new Date(value).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) : '—')

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Attendance</h1>
          <p className="text-gray-500">Track daily employee attendance, check-ins and check-outs</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button onClick={() => handleCheck('check-in', null)} className="btn btn-outline" disabled={busyId !== null}>
            <LogIn className="w-4 h-4 mr-2" /> Check In
          </button>
          <button onClick={() => handleCheck('check-out', null)} className="btn btn-outline" disabled={busyId !== null}>
            <LogOut className="w-4 h-4 mr-2" /> Check Out
          </button>
          <button onClick={openCreateModal} className="btn btn-primary">
            <Plus className="w-4 h-4 mr-2" /> Record Attendance
          </button>
        </div>
      </div>

      {error && <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}

      <div className="grid grid-cols-2 lg:grid-cols-5 gap-4">
        {[
          { label: filterDate ? 'On Selected Date' : 'This Month', value: summary.total ?? 0 },
          { label: 'Present', value: summary.present ?? 0 },
          { label: 'Absent', value: summary.absent ?? 0 },
          { label: 'Late', value: summary.late ?? 0 },
          { label: 'On Leave', value: summary.leave ?? 0 },
        ].map((card) => (
          <div key={card.label} className="card p-4">
            <p className="text-sm font-medium text-gray-500">{card.label}</p>
            <p className="text-2xl font-bold text-gray-900 mt-1">{card.value}</p>
          </div>
        ))}
      </div>

      <div className="card">
        <div className="p-4 border-b border-gray-100">
          <div className="flex flex-col md:flex-row gap-4">
            <div className="relative flex-1 max-w-md">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
              <input type="text" placeholder="Search employee..." value={search} onChange={(e) => { setSearch(e.target.value); setPage(1) }} className="input pl-10" aria-label="Search attendance" />
            </div>
            <input type="date" value={filterDate} onChange={(e) => { setFilterDate(e.target.value); setPage(1) }} className="input md:w-44" aria-label="Filter by date" />
            <select value={filterStatus} onChange={(e) => { setFilterStatus(e.target.value); setPage(1) }} className="input md:w-44" aria-label="Filter by status">
              <option value="">All Status</option>
              <option value="present">Present</option>
              <option value="absent">Absent</option>
              <option value="late">Late</option>
              <option value="leave">Leave</option>
            </select>
            <select value={filterDept} onChange={(e) => { setFilterDept(e.target.value); setPage(1) }} className="input md:w-52" aria-label="Filter by department">
              <option value="">All Departments</option>
              {departments.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
            </select>
          </div>
        </div>

        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>Date</th>
                <th>Employee</th>
                <th>Department</th>
                <th>Check In</th>
                <th>Check Out</th>
                <th>Status</th>
                <th>Hours</th>
                <th className="text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {records.length > 0 ? (
                records.map((record) => (
                  <tr key={record.id}>
                    <td className="whitespace-nowrap">{record.attendance_date}</td>
                    <td>
                      <p className="font-medium text-gray-900">{record.employee?.full_name || '—'}</p>
                      <p className="text-xs text-gray-500">{record.employee?.employee_id || ''}</p>
                    </td>
                    <td>{record.employee?.department || 'N/A'}</td>
                    <td>{fmtTime(record.check_in)}</td>
                    <td>{fmtTime(record.check_out)}</td>
                    <td>{statusBadge(record.status)}</td>
                    <td>{record.work_hours != null ? Number(record.work_hours).toFixed(1) : '—'}</td>
                    <td className="text-right">
                      <div className="flex items-center justify-end gap-1">
                        {!record.check_in && (
                          <button onClick={() => handleCheck('check-in', record.employee_id)} disabled={busyId !== null} className="btn btn-outline btn-sm" aria-label="Check in employee">Check In</button>
                        )}
                        {record.check_in && !record.check_out && (
                          <button onClick={() => handleCheck('check-out', record.employee_id)} disabled={busyId !== null} className="btn btn-outline btn-sm" aria-label="Check out employee">Check Out</button>
                        )}
                        <button onClick={() => openEditModal(record)} className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg transition-colors" aria-label="Edit attendance">
                          <Edit className="w-4 h-4" />
                        </button>
                        {isPrivileged && (
                          <button onClick={() => handleDelete(record)} className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors" aria-label="Delete attendance">
                            <Trash2 className="w-4 h-4" />
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))
              ) : (
                <tr><td colSpan={8} className="text-center py-8 text-gray-500">No attendance records found</td></tr>
              )}
            </tbody>
          </table>
        </div>

        {total > limit && (
          <div className="p-4 border-t border-gray-100 flex items-center justify-between">
            <p className="text-sm text-gray-500">Showing {((page - 1) * limit) + 1} to {Math.min(page * limit, total)} of {total}</p>
            <div className="flex space-x-2">
              <button onClick={() => setPage(page - 1)} disabled={page === 1} className="btn btn-outline btn-sm">Previous</button>
              <button onClick={() => setPage(page + 1)} disabled={page * limit >= total} className="btn btn-outline btn-sm">Next</button>
            </div>
          </div>
        )}
      </div>

      {showModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" onClick={closeModal}>
          <div className="card max-h-[90vh] w-full max-w-lg overflow-y-auto" onClick={(e) => e.stopPropagation()}>
            <div className="flex items-center justify-between border-b border-gray-100 p-4">
              <h2 className="text-lg font-semibold text-gray-900">{editing ? 'Edit Attendance' : 'Record Attendance'}</h2>
              <button type="button" onClick={closeModal} className="rounded-lg p-1.5 text-gray-500 hover:bg-gray-100" aria-label="Close"><X className="w-5 h-5" /></button>
            </div>
            <form onSubmit={handleSubmit} className="space-y-4 p-4">
              {modalError && <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{modalError}</div>}
              {!editing && (
                <div>
                  <label htmlFor="att-employee" className="label">Employee</label>
                  <select id="att-employee" value={formData.employee_id} onChange={(e) => setFormData({ ...formData, employee_id: e.target.value })} className="input" required>
                    <option value="">Select an employee</option>
                    {employees.map((emp) => (
                      <option key={emp.id} value={emp.id}>{emp.full_name} ({emp.employee_id})</option>
                    ))}
                  </select>
                </div>
              )}
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="att-date" className="label">Date</label>
                  <input id="att-date" type="date" value={formData.attendance_date} onChange={(e) => setFormData({ ...formData, attendance_date: e.target.value })} className="input" required />
                </div>
                <div>
                  <label htmlFor="att-status" className="label">Status</label>
                  <select id="att-status" value={formData.status} onChange={(e) => setFormData({ ...formData, status: e.target.value })} className="input">
                    <option value="present">Present</option>
                    <option value="absent">Absent</option>
                    <option value="late">Late</option>
                    <option value="leave">Leave</option>
                  </select>
                </div>
              </div>
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="att-checkin" className="label">Check In</label>
                  <input id="att-checkin" type="datetime-local" value={formData.check_in} onChange={(e) => setFormData({ ...formData, check_in: e.target.value })} className="input" />
                </div>
                <div>
                  <label htmlFor="att-checkout" className="label">Check Out</label>
                  <input id="att-checkout" type="datetime-local" value={formData.check_out} onChange={(e) => setFormData({ ...formData, check_out: e.target.value })} className="input" />
                </div>
              </div>
              <div>
                <label htmlFor="att-notes" className="label">Notes</label>
                <textarea id="att-notes" value={formData.notes} onChange={(e) => setFormData({ ...formData, notes: e.target.value })} className="input" rows={2} />
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button type="button" onClick={closeModal} className="btn btn-outline">Cancel</button>
                <button type="submit" disabled={submitting} className="btn btn-primary">
                  {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  {editing ? 'Update Attendance' : 'Record Attendance'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}
