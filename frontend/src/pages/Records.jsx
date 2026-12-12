import { useState, useEffect } from 'react'
import {
  Search, Plus, Edit, Trash2, Loader2, X, Paperclip, Download, FileUp
} from 'lucide-react'
import api from '../services/api'
import { format } from 'date-fns'

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || fallback
}

export default function Records() {
  const [records, setRecords] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [departments, setDepartments] = useState([])
  const [filterDept, setFilterDept] = useState('')
  const [filterStatus, setFilterStatus] = useState('')
  const [filterCategory, setFilterCategory] = useState('')
  const [categories, setCategories] = useState([])
  const [showModal, setShowModal] = useState(false)
  const [editingRecord, setEditingRecord] = useState(null)
  const [formData, setFormData] = useState({
    title: '',
    reference_no: '',
    category: '',
    description: '',
    department_id: '',
    record_date: '',
    status: 'draft',
  })
  const [submitting, setSubmitting] = useState(false)

  const limit = 10

  const fetchRecords = async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      })
      if (search) params.append('search', search)
      if (filterDept) params.append('department_id', filterDept)
      if (filterStatus) params.append('status', filterStatus)
      if (filterCategory) params.append('category', filterCategory)
      const response = await api.get(`/records?${params}`)
      setRecords(response.data.data || [])
      setTotal(response.data.meta?.total || 0)
      
      const allCats = [...new Set((response.data.data || []).map(r => r.category).filter(Boolean))]
      setCategories(allCats)
    } catch (err) {
      setError('Failed to load records')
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

  useEffect(() => {
    fetchRecords()
    fetchDepartments()
  }, [page, search, filterDept, filterStatus, filterCategory])

  const handleSearch = (e) => {
    setSearch(e.target.value)
    setPage(1)
  }

  const openCreateModal = () => {
    setError('')
    setEditingRecord(null)
    setFormData({
      title: '',
      reference_no: '',
      category: '',
      description: '',
      department_id: '',
      record_date: '',
      status: 'draft',
    })
    setShowModal(true)
  }

  const openEditModal = (record) => {
    setError('')
    setEditingRecord(record)
    setFormData({
      title: record.title,
      reference_no: record.reference_no,
      category: record.category || '',
      description: record.description || '',
      department_id: record.department_id?.toString() || '',
      record_date: record.record_date ? record.record_date.split('T')[0] : '',
      status: record.status,
    })
    setShowModal(true)
  }

  const closeModal = () => {
    setShowModal(false)
    setEditingRecord(null)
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
      if (data.record_date) data.record_date = new Date(data.record_date).toISOString()

      if (editingRecord) {
        await api.put(`/records/${editingRecord.id}`, data)
      } else {
        await api.post('/records', data)
      }
      closeModal()
      fetchRecords()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to save record'))
    } finally {
      setSubmitting(false)
    }
  }

  const handleDelete = async (record) => {
    if (!window.confirm(`Are you sure you want to delete "${record.title}"?`)) return
    try {
      await api.delete(`/records/${record.id}`)
      fetchRecords()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to delete record'))
    }
  }

  const getStatusBadge = (status) => {
    const badges = {
      draft: 'badge-gray',
      submitted: 'badge-info',
      under_review: 'badge-purple',
      approved: 'badge-success',
      rejected: 'badge-danger',
      archived: 'badge-warning',
    }
    const label = status === 'under_review' ? 'Under Review' : status.charAt(0).toUpperCase() + status.slice(1)
    return (
      <span className={`badge ${badges[status] || 'badge-gray'}`}>
        {label}
      </span>
    )
  }

  const statuses = [
    { value: 'draft', label: 'Draft' },
    { value: 'submitted', label: 'Submitted' },
    { value: 'archived', label: 'Archived' },
  ]

  const filterStatuses = [
    { value: 'draft', label: 'Draft' },
    { value: 'submitted', label: 'Submitted' },
    { value: 'under_review', label: 'Under Review' },
    { value: 'approved', label: 'Approved' },
    { value: 'rejected', label: 'Rejected' },
    { value: 'archived', label: 'Archived' },
  ]

  const handleUpload = async (record, file) => {
    if (!file) return
    setError('')
    try {
      const formData = new FormData()
      formData.append('file', file)
      await api.post(`/records/${record.id}/attachment`, formData, { headers: { 'Content-Type': 'multipart/form-data' } })
      fetchRecords()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to upload attachment'))
    }
  }

  const handleDownload = async (record) => {
    setError('')
    try {
      const response = await api.get(`/records/${record.id}/download`, { responseType: 'blob' })
      const url = URL.createObjectURL(new Blob([response.data]))
      const a = document.createElement('a')
      a.href = url
      a.download = record.file_name || 'attachment'
      a.click()
      URL.revokeObjectURL(url)
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to download attachment'))
    }
  }

  const handleRemoveAttachment = async (record) => {
    if (!window.confirm(`Remove attachment "${record.file_name}"?`)) return
    setError('')
    try {
      await api.delete(`/records/${record.id}/attachment`)
      fetchRecords()
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to remove attachment'))
    }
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
          <h1 className="text-2xl font-bold text-gray-900">Administrative Records</h1>
          <p className="text-gray-500">Manage institutional records and documents</p>
        </div>
        <button onClick={openCreateModal} className="btn btn-primary">
          <Plus className="w-4 h-4 mr-2" />
          Create Record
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
                placeholder="Search records..."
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
              {filterStatuses.map(s => <option key={s.value} value={s.value}>{s.label}</option>)}
            </select>
            <select
              value={filterCategory}
              onChange={(e) => { setFilterCategory(e.target.value); setPage(1); }}
              className="input"
            >
              <option value="">All Categories</option>
              {categories.map(c => <option key={c} value={c}>{c}</option>)}
            </select>
          </div>
        </div>

        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>Record</th>
                <th>Reference No.</th>
                <th>Category</th>
                <th>Department</th>
                <th>Status</th>
                <th>Attachment</th>
                <th>Record Date</th>
                <th className="text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {records.length > 0 ? (
                records.map((record) => (
                  <tr key={record.id}>
                    <td>
                      <div>
                        <p className="font-medium text-gray-900">{record.title}</p>
                        {record.description && <p className="text-sm text-gray-500 truncate max-w-xs">{record.description}</p>}
                      </div>
                    </td>
                    <td>
                      <span className="font-mono text-sm bg-gray-100 px-2 py-0.5 rounded">{record.reference_no}</span>
                    </td>
                    <td className="text-sm text-gray-600">{record.category || 'N/A'}</td>
                    <td className="text-sm text-gray-600">{record.department?.name || 'N/A'}</td>
                    <td>{getStatusBadge(record.status)}</td>
                    <td className="text-sm text-gray-600">
                      {record.has_file ? (
                        <span className="inline-flex items-center gap-1">
                          <Paperclip className="w-4 h-4 text-gray-400" />
                          <span className="max-w-[140px] truncate" title={record.file_name}>{record.file_name}</span>
                        </span>
                      ) : 'N/A'}
                    </td>
                    <td className="text-sm text-gray-500">
                      {record.record_date ? format(new Date(record.record_date), 'MMM d, yyyy') : 'N/A'}
                    </td>
                    <td className="text-right">
                      <div className="flex items-center justify-end space-x-2">
                        <label
                          className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg transition-colors cursor-pointer"
                          aria-label="Upload attachment"
                          title="Upload attachment"
                        >
                          <FileUp className="w-4 h-4" />
                          <input
                            type="file"
                            className="hidden"
                            accept=".pdf,.png,.jpg,.jpeg,.gif,.doc,.docx,.xls,.xlsx,.txt,.csv,.zip"
                            onChange={(e) => { handleUpload(record, e.target.files?.[0]); e.target.value = '' }}
                          />
                        </label>
                        {record.has_file && (
                          <>
                            <button
                              onClick={() => handleDownload(record)}
                              className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg transition-colors"
                              aria-label="Download attachment"
                              title="Download attachment"
                            >
                              <Download className="w-4 h-4" />
                            </button>
                            <button
                              onClick={() => handleRemoveAttachment(record)}
                              className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors"
                              aria-label="Remove attachment"
                              title="Remove attachment"
                            >
                              <Paperclip className="w-4 h-4" />
                            </button>
                          </>
                        )}
                        <button
                          onClick={() => openEditModal(record)}
                          className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg transition-colors"
                          aria-label="Edit record"
                        >
                          <Edit className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => handleDelete(record)}
                          className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors"
                          aria-label="Delete record"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={8} className="text-center py-8 text-gray-500">No records found</td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        {total > limit && (
          <div className="p-4 border-t border-gray-100 flex items-center justify-between">
            <p className="text-sm text-gray-500">
              Showing {((page - 1) * limit) + 1} to {Math.min(page * limit, total)} of {total} records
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
                {editingRecord ? 'Edit Record' : 'Create Record'}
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
                <label htmlFor="rec-title" className="label">Title</label>
                <input
                  id="rec-title"
                  type="text"
                  value={formData.title}
                  onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                  className="input"
                  required
                />
              </div>
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="rec-ref" className="label">Reference No.</label>
                  <input
                    id="rec-ref"
                    type="text"
                    value={formData.reference_no}
                    onChange={(e) => setFormData({ ...formData, reference_no: e.target.value })}
                    className="input"
                    required
                  />
                </div>
                <div>
                  <label htmlFor="rec-category" className="label">Category</label>
                  <input
                    id="rec-category"
                    type="text"
                    value={formData.category}
                    onChange={(e) => setFormData({ ...formData, category: e.target.value })}
                    className="input"
                    list="rec-categories"
                    placeholder="e.g. correspondence"
                  />
                  <datalist id="rec-categories">
                    {categories.map((c) => (
                      <option key={c} value={c} />
                    ))}
                  </datalist>
                </div>
              </div>
              <div>
                <label htmlFor="rec-description" className="label">Description</label>
                <textarea
                  id="rec-description"
                  value={formData.description}
                  onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                  className="input"
                  rows={3}
                />
              </div>
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="rec-department" className="label">Department</label>
                  <select
                    id="rec-department"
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
                  <label htmlFor="rec-date" className="label">Record Date</label>
                  <input
                    id="rec-date"
                    type="date"
                    value={formData.record_date}
                    onChange={(e) => setFormData({ ...formData, record_date: e.target.value })}
                    className="input"
                  />
                </div>
              </div>
              <div>
                <label htmlFor="rec-status" className="label">Status</label>
                <select
                  id="rec-status"
                  value={formData.status}
                  onChange={(e) => setFormData({ ...formData, status: e.target.value })}
                  className="input"
                >
                  {statuses.map((s) => (
                    <option key={s.value} value={s.value}>{s.label}</option>
                  ))}
                  {formData.status && !statuses.some((s) => s.value === formData.status) && (
                    <option value={formData.status}>
                      {formData.status === 'under_review' ? 'Under Review' : formData.status} (managed via Document Approvals)
                    </option>
                  )}
                </select>
                <p className="text-xs text-gray-500 mt-1">Approval transitions (review / approve / reject) are managed in Document Approvals.</p>
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button type="button" onClick={closeModal} className="btn btn-outline">
                  Cancel
                </button>
                <button type="submit" disabled={submitting} className="btn btn-primary">
                  {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  {editingRecord ? 'Update Record' : 'Create Record'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}