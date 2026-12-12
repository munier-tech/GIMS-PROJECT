import { useState, useEffect } from 'react'
import { Search, Loader2, X, Eye, Send, FileSearch, CheckCircle2, XCircle } from 'lucide-react'
import { formatDistanceToNow } from 'date-fns'
import api from '../services/api'
import { useAuth } from '../context/AuthContext'

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || err.response?.data?.error || fallback
}

const statusBadges = {
  draft: 'badge-gray',
  submitted: 'badge-info',
  under_review: 'badge-purple',
  approved: 'badge-success',
  rejected: 'badge-danger',
  archived: 'badge-warning',
}

const statusLabel = (status) =>
  status === 'under_review' ? 'Under Review' : (status ? status.charAt(0).toUpperCase() + status.slice(1) : 'N/A')

export default function Approvals() {
  const { user } = useAuth()
  const isApprover = ['SUPER_ADMIN', 'ADMIN', 'DEPARTMENT_HEAD'].includes(user?.role_name)
  const [records, setRecords] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [tab, setTab] = useState('queue')
  const [filterStatus, setFilterStatus] = useState('')
  const [detail, setDetail] = useState(null)
  const [detailLoading, setDetailLoading] = useState(false)
  const [comment, setComment] = useState('')
  const [actionError, setActionError] = useState('')
  const [acting, setActing] = useState(false)

  const limit = 10

  const fetchRecords = async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({ page: page.toString(), limit: limit.toString() })
      if (search) params.append('search', search)
      if (filterStatus) params.append('status', filterStatus)
      if (tab === 'mine') params.append('queue', 'mine')
      const response = await api.get(`/approvals?${params}`)
      setRecords(response.data.data || [])
      setTotal(response.data.meta?.total || 0)
    } catch {
      setError('Failed to load document approvals')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { fetchRecords() }, [page, search, filterStatus, tab])

  const openDetail = async (record) => {
    setActionError(''); setComment('')
    setDetailLoading(true)
    try {
      const response = await api.get(`/approvals/records/${record.id}`)
      setDetail(response.data.data)
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to load approval detail'))
    } finally {
      setDetailLoading(false)
    }
  }

  const closeDetail = () => { setDetail(null); setComment(''); setActionError('') }

  const handleAction = async (action) => {
    if (!detail?.record) return
    setActionError('')
    if (action === 'reject' && !comment.trim()) {
      setActionError('A comment is required when rejecting a record.')
      return
    }
    setActing(true)
    try {
      const response = await api.post(`/approvals/records/${detail.record.id}/${action}`, { comment: comment.trim() })
      setDetail(response.data.data)
      setComment('')
      fetchRecords()
    } catch (err) {
      setActionError(getErrorMessage(err, 'Failed to complete approval action'))
    } finally {
      setActing(false)
    }
  }

  const statusBadge = (status) => (
    <span className={`badge ${statusBadges[status] || 'badge-gray'}`}>{statusLabel(status)}</span>
  )

  if (loading && records.length === 0) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-primary-600" />
      </div>
    )
  }

  const currentStatus = detail?.record?.status
  const isCreator = detail?.record?.created_by_id === user?.id

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Document Approvals</h1>
        <p className="text-gray-500">Submit documents, track reviews and approval history</p>
      </div>

      {error && <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}

      <div className="flex flex-col gap-4">
        <div className="flex gap-2">
          <button type="button" onClick={() => { setTab('queue'); setPage(1); setFilterStatus('') }} className={`btn btn-sm ${tab === 'queue' ? 'btn-primary' : 'btn-outline'}`}>
            Approval Queue
          </button>
          <button type="button" onClick={() => { setTab('mine'); setPage(1); setFilterStatus('') }} className={`btn btn-sm ${tab === 'mine' ? 'btn-primary' : 'btn-outline'}`}>
            My Documents
          </button>
        </div>
        <div className="flex flex-col sm:flex-row gap-4">
          <div className="relative flex-1 max-w-md">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
            <input type="text" placeholder="Search documents..." value={search} onChange={(e) => { setSearch(e.target.value); setPage(1) }} className="input pl-10" aria-label="Search approvals" />
          </div>
          <select value={filterStatus} onChange={(e) => { setFilterStatus(e.target.value); setPage(1) }} className="input sm:w-52" aria-label="Filter by status">
            <option value="">All Status</option>
            <option value="draft">Draft</option>
            <option value="submitted">Submitted</option>
            <option value="under_review">Under Review</option>
            <option value="approved">Approved</option>
            <option value="rejected">Rejected</option>
            <option value="archived">Archived</option>
          </select>
        </div>
      </div>

      <div className="card">
        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>Document</th>
                <th>Reference No.</th>
                <th>Department</th>
                <th>Submitted By</th>
                <th>Status</th>
                <th className="text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {records.length > 0 ? (
                records.map((record) => (
                  <tr key={record.id}>
                    <td>
                      <p className="font-medium text-gray-900">{record.title}</p>
                      {record.description && <p className="text-sm text-gray-500 truncate max-w-xs">{record.description}</p>}
                    </td>
                    <td><span className="font-mono text-sm bg-gray-100 px-2 py-0.5 rounded">{record.reference_no}</span></td>
                    <td className="text-sm text-gray-600">{record.department?.name || 'N/A'}</td>
                    <td className="text-sm text-gray-600">{record.created_by?.full_name || 'N/A'}</td>
                    <td>{statusBadge(record.status)}</td>
                    <td className="text-right">
                      <button onClick={() => openDetail(record)} className="btn btn-outline btn-sm" aria-label="View approval detail">
                        <Eye className="w-4 h-4 mr-1" /> View
                      </button>
                    </td>
                  </tr>
                ))
              ) : (
                <tr><td colSpan={6} className="text-center py-8 text-gray-500">{tab === 'mine' ? 'No documents found' : 'No documents awaiting approval'}</td></tr>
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

      {detailLoading && (
        <div className="flex items-center justify-center py-10"><Loader2 className="w-8 h-8 animate-spin text-primary-600" /></div>
      )}

      {detail && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" onClick={closeDetail}>
          <div className="card max-h-[90vh] w-full max-w-2xl overflow-y-auto" onClick={(e) => e.stopPropagation()}>
            <div className="flex items-center justify-between border-b border-gray-100 p-4">
              <div>
                <h2 className="text-lg font-semibold text-gray-900">{detail.record.title}</h2>
                <p className="text-sm text-gray-500">
                  <span className="font-mono">{detail.record.reference_no}</span> • {detail.record.department?.name || 'N/A'} • {statusBadge(detail.record.status)}
                </p>
              </div>
              <button type="button" onClick={closeDetail} className="rounded-lg p-1.5 text-gray-500 hover:bg-gray-100" aria-label="Close"><X className="w-5 h-5" /></button>
            </div>
            <div className="space-y-5 p-4">
              {detail.record.description && <p className="text-sm text-gray-600">{detail.record.description}</p>}
              <p className="text-sm text-gray-500">
                Created by {detail.record.created_by?.full_name || '—'}
                {detail.record.has_file ? ` • Attachment: ${detail.record.file_name}` : ' • No attachment'}
              </p>

              <div>
                <h3 className="text-sm font-semibold text-gray-900 mb-2">Approval History</h3>
                {detail.approvals?.length > 0 ? (
                  <ol className="space-y-3">
                    {detail.approvals.map((entry) => (
                      <li key={entry.id} className="flex gap-3">
                        <div className="p-2 rounded-lg bg-gray-100 text-gray-600 h-fit">
                          {entry.action === 'APPROVE' ? <CheckCircle2 className="w-4 h-4 text-green-600" />
                            : entry.action === 'REJECT' ? <XCircle className="w-4 h-4 text-red-600" />
                            : entry.action === 'REVIEW' ? <FileSearch className="w-4 h-4 text-purple-600" />
                            : <Send className="w-4 h-4 text-blue-600" />}
                        </div>
                        <div className="min-w-0">
                          <p className="text-sm text-gray-900">
                            <span className="font-medium">{entry.action}</span> by {entry.actor?.full_name || '—'}
                            <span className="text-gray-500"> • {statusLabel(entry.from_status)} → {statusLabel(entry.to_status)}</span>
                          </p>
                          {entry.comment && <p className="text-sm text-gray-600">“{entry.comment}”</p>}
                          <p className="text-xs text-gray-400">{entry.created_at ? formatDistanceToNow(new Date(entry.created_at), { addSuffix: true }) : ''}</p>
                        </div>
                      </li>
                    ))}
                  </ol>
                ) : (
                  <p className="text-sm text-gray-500">No approval actions yet.</p>
                )}
              </div>

              {actionError && <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{actionError}</div>}

              <div>
                <label htmlFor="approval-comment" className="label">Comment {currentStatus === 'submitted' || currentStatus === 'under_review' ? '(required when rejecting)' : '(optional)'}</label>
                <textarea id="approval-comment" value={comment} onChange={(e) => setComment(e.target.value)} className="input" rows={2} placeholder="Add a comment for this action..." />
              </div>

              <div className="flex flex-wrap justify-end gap-2">
                {(currentStatus === 'draft' || currentStatus === 'rejected') && (isCreator || isApprover) && (
                  <button type="button" disabled={acting} onClick={() => handleAction('submit')} className="btn btn-primary">
                    {acting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />} Submit for Approval
                  </button>
                )}
                {isApprover && currentStatus === 'submitted' && (
                  <>
                    <button type="button" disabled={acting} onClick={() => handleAction('review')} className="btn btn-outline">
                      <FileSearch className="w-4 h-4 mr-2" /> Mark Under Review
                    </button>
                    <button type="button" disabled={acting} onClick={() => handleAction('reject')} className="btn btn-danger">
                      <XCircle className="w-4 h-4 mr-2" /> Reject
                    </button>
                  </>
                )}
                {isApprover && currentStatus === 'under_review' && (
                  <>
                    <button type="button" disabled={acting} onClick={() => handleAction('approve')} className="btn btn-primary">
                      <CheckCircle2 className="w-4 h-4 mr-2" /> Approve
                    </button>
                    <button type="button" disabled={acting} onClick={() => handleAction('reject')} className="btn btn-danger">
                      <XCircle className="w-4 h-4 mr-2" /> Reject
                    </button>
                  </>
                )}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
