import { useState, useEffect, useCallback } from 'react'
import {
  Download, Loader2, Users, Building2, FileText, TrendingUp, Landmark, FileSpreadsheet, FileDown, Search
} from 'lucide-react'
import api from '../services/api'
import {
  BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend,
  PieChart, Pie, Cell, ResponsiveContainer
} from 'recharts'

const COLORS = ['#1e40af', '#059669', '#7c3aed', '#ea580c', '#dc2626', '#0891b2', '#65a30d', '#9333ea']

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || err.response?.data?.error || fallback
}

const downloadBlob = async (path, params, fallbackName) => {
  const qs = new URLSearchParams(params)
  const response = await api.get(`${path}?${qs}`, { responseType: 'blob' })
  const disposition = response.headers['content-disposition'] || ''
  const match = disposition.match(/filename="([^"]+)"/)
  const url = URL.createObjectURL(new Blob([response.data]))
  const a = document.createElement('a')
  a.href = url
  a.download = match ? match[1] : fallbackName
  a.click()
  URL.revokeObjectURL(url)
}

function useDepartmentsSimple() {
  const [departments, setDepartments] = useState([])
  useEffect(() => {
    api.get('/departments/simple')
      .then((res) => setDepartments(res.data.data || []))
      .catch(() => setDepartments([]))
  }, [])
  return departments
}

function ExportButtons({ onExport, busy }) {
  return (
    <div className="flex gap-2">
      <button type="button" className="btn btn-outline btn-sm" disabled={busy} onClick={() => onExport('xlsx')}>
        <FileSpreadsheet className="w-4 h-4 mr-2" /> Excel
      </button>
      <button type="button" className="btn btn-outline btn-sm" disabled={busy} onClick={() => onExport('pdf')}>
        <FileDown className="w-4 h-4 mr-2" /> PDF
      </button>
    </div>
  )
}

function SummaryChips({ items }) {
  if (!items?.length) return null
  return (
    <div className="flex flex-wrap gap-2">
      {items.map((item) => (
        <span key={item.label} className="inline-flex items-center gap-1.5 rounded-full bg-primary-50 px-3 py-1 text-sm text-primary-900">
          {item.label}: <strong>{item.value}</strong>
        </span>
      ))}
    </div>
  )
}

function ReportState({ loading, error, empty, emptyText }) {
  if (loading) {
    return (
      <div className="flex items-center justify-center py-16">
        <Loader2 className="w-8 h-8 animate-spin text-primary-600" />
      </div>
    )
  }
  if (error) {
    return <div className="m-5 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
  }
  if (empty) {
    return <p className="px-5 py-10 text-center text-sm text-gray-500">{emptyText}</p>
  }
  return null
}

function Pagination({ page, setPage, total, limit }) {
  if (total <= limit) return null
  return (
    <div className="flex items-center justify-between border-t border-gray-100 p-4">
      <p className="text-sm text-gray-500">
        Showing {((page - 1) * limit) + 1} to {Math.min(page * limit, total)} of {total}
      </p>
      <div className="flex space-x-2">
        <button type="button" onClick={() => setPage(page - 1)} disabled={page === 1} className="btn btn-outline btn-sm">Previous</button>
        <button type="button" onClick={() => setPage(page + 1)} disabled={page * limit >= total} className="btn btn-outline btn-sm">Next</button>
      </div>
    </div>
  )
}

const statusBadge = (status) => {
  const map = {
    draft: 'badge-gray', submitted: 'badge-info', under_review: 'badge-purple',
    approved: 'badge-success', rejected: 'badge-danger', archived: 'badge-warning',
    active: 'badge-success', inactive: 'badge-gray',
  }
  const label = status === 'under_review' ? 'Under Review' : (status ? status.charAt(0).toUpperCase() + status.slice(1) : 'N/A')
  return <span className={`badge ${map[status] || 'badge-gray'}`}>{label}</span>
}

function RecordsReportSection() {
  const departments = useDepartmentsSimple()
  const [rows, setRows] = useState([])
  const [total, setTotal] = useState(0)
  const [summary, setSummary] = useState({ total: 0, by_status: {}, by_category: {}, creators: [] })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [exporting, setExporting] = useState('')
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState({ search: '', date_from: '', date_to: '', department_id: '', category: '', status: '', created_by_id: '' })
  const limit = 10

  const buildParams = useCallback((extra = {}) => {
    const params = { page: page.toString(), limit: limit.toString(), ...extra }
    Object.entries(filters).forEach(([k, v]) => { if (v) params[k] = v })
    return params
  }, [filters, page])

  useEffect(() => {
    const fetchReport = async () => {
      try {
        setLoading(true); setError('')
        const res = await api.get(`/reports/records?${new URLSearchParams(buildParams())}`)
        setRows(res.data.data?.data || [])
        setTotal(res.data.data?.total || 0)
        setSummary(res.data.data?.summary || { total: 0, by_status: {}, by_category: {}, creators: [] })
      } catch (err) {
        setError(getErrorMessage(err, 'Failed to load records report'))
        setRows([])
      } finally { setLoading(false) }
    }
    fetchReport()
  }, [buildParams])

  const setFilter = (key, value) => { setFilters((f) => ({ ...f, [key]: value })); setPage(1) }

  const handleExport = async (format) => {
    setExporting(format); setError('')
    try {
      await downloadBlob('/reports/records/export', buildParams({ format }), `records-report.${format}`)
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to export records report'))
    } finally { setExporting('') }
  }

  const chips = [
    { label: 'Total', value: summary.total ?? 0 },
    ...Object.entries(summary.by_status || {}).map(([k, v]) => ({ label: k === 'under_review' ? 'Under Review' : k, value: v })),
    ...Object.entries(summary.by_category || {}).map(([k, v]) => ({ label: `Category: ${k}`, value: v })),
  ]

  return (
    <div className="card">
      <div className="flex flex-col gap-3 border-b border-gray-100 p-5 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-lg font-semibold text-gray-900">Records Report</h2>
          <p className="text-sm text-gray-500">All institutional records and documents</p>
        </div>
        <ExportButtons onExport={handleExport} busy={exporting !== ''} />
      </div>
      <div className="space-y-4 border-b border-gray-100 p-5">
        <div className="flex flex-col gap-3 lg:flex-row lg:flex-wrap">
          <div className="relative flex-1 min-w-[200px]">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
            <input type="text" placeholder="Search title or reference no..." value={filters.search} onChange={(e) => setFilter('search', e.target.value)} className="input pl-10" aria-label="Search records report" />
          </div>
          <input type="date" value={filters.date_from} onChange={(e) => setFilter('date_from', e.target.value)} className="input lg:w-44" aria-label="Records from date" />
          <input type="date" value={filters.date_to} onChange={(e) => setFilter('date_to', e.target.value)} className="input lg:w-44" aria-label="Records to date" />
          <select value={filters.department_id} onChange={(e) => setFilter('department_id', e.target.value)} className="input lg:w-48" aria-label="Filter by department">
            <option value="">All Departments</option>
            {departments.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
          </select>
          <select value={filters.category} onChange={(e) => setFilter('category', e.target.value)} className="input lg:w-44" aria-label="Filter by category">
            <option value="">All Categories</option>
            {Object.keys(summary.by_category || {}).map((c) => <option key={c} value={c}>{c}</option>)}
          </select>
          <select value={filters.status} onChange={(e) => setFilter('status', e.target.value)} className="input lg:w-44" aria-label="Filter by status">
            <option value="">All Status</option>
            <option value="draft">Draft</option>
            <option value="submitted">Submitted</option>
            <option value="under_review">Under Review</option>
            <option value="approved">Approved</option>
            <option value="rejected">Rejected</option>
            <option value="archived">Archived</option>
          </select>
          <select value={filters.created_by_id} onChange={(e) => setFilter('created_by_id', e.target.value)} className="input lg:w-48" aria-label="Filter by creator">
            <option value="">All Creators</option>
            {(summary.creators || []).map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </div>
        <SummaryChips items={chips} />
      </div>
      <ReportState loading={loading} error={error} empty={!loading && !error && rows.length === 0} emptyText="No records match the selected filters" />
      {!loading && !error && rows.length > 0 && (
        <>
          <div className="table-container">
            <table className="table">
              <thead><tr><th>Reference No.</th><th>Title</th><th>Category</th><th>Department</th><th>Created By</th><th>Creation Date</th><th>Status</th></tr></thead>
              <tbody>
                {rows.map((r) => (
                  <tr key={r.id}>
                    <td><span className="font-mono text-sm bg-gray-100 px-2 py-0.5 rounded">{r.reference_no}</span></td>
                    <td className="font-medium text-gray-900">{r.title}</td>
                    <td>{r.category || 'N/A'}</td>
                    <td>{r.department?.name || 'N/A'}</td>
                    <td>{r.created_by?.full_name || 'N/A'}</td>
                    <td>{r.created_at ? new Date(r.created_at).toLocaleDateString() : 'N/A'}</td>
                    <td>{statusBadge(r.status)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pagination page={page} setPage={setPage} total={total} limit={limit} />
        </>
      )}
    </div>
  )
}

function EmployeesReportSection() {
  const departments = useDepartmentsSimple()
  const [rows, setRows] = useState([])
  const [total, setTotal] = useState(0)
  const [summary, setSummary] = useState({ total: 0, by_department: [], by_status: {}, job_titles: [] })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [exporting, setExporting] = useState('')
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState({ search: '', department_id: '', job_title: '', status: '', date_from: '', date_to: '' })
  const limit = 10

  const buildParams = useCallback((extra = {}) => {
    const params = { page: page.toString(), limit: limit.toString(), ...extra }
    Object.entries(filters).forEach(([k, v]) => { if (v) params[k] = v })
    return params
  }, [filters, page])

  useEffect(() => {
    const fetchReport = async () => {
      try {
        setLoading(true); setError('')
        const res = await api.get(`/reports/employees?${new URLSearchParams(buildParams())}`)
        setRows(res.data.data?.data || [])
        setTotal(res.data.data?.total || 0)
        setSummary(res.data.data?.summary || { total: 0, by_department: [], by_status: {}, job_titles: [] })
      } catch (err) {
        setError(getErrorMessage(err, 'Failed to load employee report'))
        setRows([])
      } finally { setLoading(false) }
    }
    fetchReport()
  }, [buildParams])

  const setFilter = (key, value) => { setFilters((f) => ({ ...f, [key]: value })); setPage(1) }

  const handleExport = async (format) => {
    setExporting(format); setError('')
    try {
      await downloadBlob('/reports/employees/export', buildParams({ format }), `employee-report.${format}`)
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to export employee report'))
    } finally { setExporting('') }
  }

  const chips = [
    { label: 'Total Employees', value: summary.total ?? 0 },
    ...Object.entries(summary.by_status || {}).map(([k, v]) => ({ label: k, value: v })),
    ...(summary.by_department || []).map((d) => ({ label: d.name, value: d.count })),
  ]

  return (
    <div className="card">
      <div className="flex flex-col gap-3 border-b border-gray-100 p-5 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-lg font-semibold text-gray-900">Employee Report</h2>
          <p className="text-sm text-gray-500">Employee information across departments</p>
        </div>
        <ExportButtons onExport={handleExport} busy={exporting !== ''} />
      </div>
      <div className="space-y-4 border-b border-gray-100 p-5">
        <div className="flex flex-col gap-3 lg:flex-row lg:flex-wrap">
          <div className="relative flex-1 min-w-[200px]">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
            <input type="text" placeholder="Search name, employee no, email..." value={filters.search} onChange={(e) => setFilter('search', e.target.value)} className="input pl-10" aria-label="Search employee report" />
          </div>
          <select value={filters.department_id} onChange={(e) => setFilter('department_id', e.target.value)} className="input lg:w-48" aria-label="Filter by department">
            <option value="">All Departments</option>
            {departments.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
          </select>
          <select value={filters.job_title} onChange={(e) => setFilter('job_title', e.target.value)} className="input lg:w-48" aria-label="Filter by job title">
            <option value="">All Job Titles</option>
            {(summary.job_titles || []).map((t) => <option key={t} value={t}>{t}</option>)}
          </select>
          <select value={filters.status} onChange={(e) => setFilter('status', e.target.value)} className="input lg:w-44" aria-label="Filter by employment status">
            <option value="">All Status</option>
            <option value="active">Active</option>
            <option value="inactive">Inactive</option>
            <option value="archived">Archived</option>
          </select>
          <input type="date" value={filters.date_from} onChange={(e) => setFilter('date_from', e.target.value)} className="input lg:w-44" aria-label="Joining from date" />
          <input type="date" value={filters.date_to} onChange={(e) => setFilter('date_to', e.target.value)} className="input lg:w-44" aria-label="Joining to date" />
        </div>
        <SummaryChips items={chips} />
      </div>
      <ReportState loading={loading} error={error} empty={!loading && !error && rows.length === 0} emptyText="No employees match the selected filters" />
      {!loading && !error && rows.length > 0 && (
        <>
          <div className="table-container">
            <table className="table">
              <thead><tr><th>Employee No.</th><th>Name</th><th>Department</th><th>Job Title</th><th>Contact</th><th>Status</th><th>Joining Date</th></tr></thead>
              <tbody>
                {rows.map((e) => (
                  <tr key={e.id}>
                    <td><span className="font-mono text-sm bg-gray-100 px-2 py-0.5 rounded">{e.employee_id}</span></td>
                    <td className="font-medium text-gray-900">{e.full_name}</td>
                    <td>{e.department?.name || 'N/A'}</td>
                    <td>{e.job_title || 'N/A'}</td>
                    <td>
                      <p>{e.email || '—'}</p>
                      <p className="text-xs text-gray-500">{e.phone || ''}</p>
                    </td>
                    <td>{statusBadge(e.status)}</td>
                    <td>{e.employment_date ? new Date(e.employment_date).toLocaleDateString() : 'N/A'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pagination page={page} setPage={setPage} total={total} limit={limit} />
        </>
      )}
    </div>
  )
}

function DepartmentsReportSection({ masters = false }) {
  const [rows, setRows] = useState([])
  const [total, setTotal] = useState(0)
  const [summary, setSummary] = useState({ total: 0, active: 0, inactive: 0, employee_distribution: [], heads: [] })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [exporting, setExporting] = useState('')
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState({ search: '', status: '', head_id: '' })
  const limit = 10
  const endpoint = masters ? '/reports/department-masters' : '/reports/departments'

  const buildParams = useCallback((extra = {}) => {
    const params = { page: page.toString(), limit: limit.toString(), ...extra }
    Object.entries(filters).forEach(([k, v]) => { if (v) params[k] = v })
    return params
  }, [filters, page])

  useEffect(() => {
    const fetchReport = async () => {
      try {
        setLoading(true); setError('')
        const res = await api.get(`${endpoint}?${new URLSearchParams(buildParams())}`)
        setRows(res.data.data?.data || [])
        setTotal(res.data.data?.total || 0)
        setSummary(res.data.data?.summary || { total: 0, active: 0, inactive: 0, employee_distribution: [], heads: [] })
      } catch (err) {
        setError(getErrorMessage(err, masters ? 'Failed to load department masters report' : 'Failed to load department report'))
        setRows([])
      } finally { setLoading(false) }
    }
    fetchReport()
  }, [buildParams, endpoint, masters])

  const setFilter = (key, value) => { setFilters((f) => ({ ...f, [key]: value })); setPage(1) }

  const handleExport = async (format) => {
    setExporting(format); setError('')
    try {
      await downloadBlob(`${endpoint}/export`, buildParams({ format }), `${masters ? 'department-masters' : 'department'}-report.${format}`)
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to export report'))
    } finally { setExporting('') }
  }

  const chips = [
    { label: 'Total Departments', value: summary.total ?? 0 },
    { label: 'Active', value: summary.active ?? 0 },
    { label: 'Inactive', value: summary.inactive ?? 0 },
    ...((summary.employee_distribution || []).map((d) => ({ label: `${d.name} staff`, value: d.count }))),
  ]

  return (
    <div className="card">
      <div className="flex flex-col gap-3 border-b border-gray-100 p-5 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-lg font-semibold text-gray-900">{masters ? 'Department Masters Report' : 'Department Report'}</h2>
          <p className="text-sm text-gray-500">
            {masters
              ? 'Canonical department master (registry) data with heads and linked counts'
              : 'Departments with heads, employee counts and status'}
          </p>
        </div>
        <ExportButtons onExport={handleExport} busy={exporting !== ''} />
      </div>
      <div className="space-y-4 border-b border-gray-100 p-5">
        <div className="flex flex-col gap-3 lg:flex-row lg:flex-wrap">
          <div className="relative flex-1 min-w-[200px]">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
            <input type="text" placeholder="Search department name or code..." value={filters.search} onChange={(e) => setFilter('search', e.target.value)} className="input pl-10" aria-label="Search department report" />
          </div>
          <select value={filters.status} onChange={(e) => setFilter('status', e.target.value)} className="input lg:w-44" aria-label="Filter by department status">
            <option value="">All Status</option>
            <option value="active">Active</option>
            <option value="inactive">Inactive</option>
          </select>
          <select value={filters.head_id} onChange={(e) => setFilter('head_id', e.target.value)} className="input lg:w-52" aria-label="Filter by department head">
            <option value="">All Department Heads</option>
            {(summary.heads || []).map((h) => <option key={h.id} value={h.id}>{h.name}</option>)}
          </select>
        </div>
        <SummaryChips items={chips} />
      </div>
      <ReportState loading={loading} error={error} empty={!loading && !error && rows.length === 0} emptyText="No departments match the selected filters" />
      {!loading && !error && rows.length > 0 && (
        <>
          <div className="table-container">
            <table className="table">
              <thead>
                <tr>
                  {masters ? (
                    <><th>Master Code</th><th>Department Name</th><th>Department Head</th><th>Head No.</th><th>Employees</th><th>Records</th><th>Status</th><th>Created</th><th>Updated</th></>
                  ) : (
                    <><th>Department Name</th><th>Code</th><th>Department Head</th><th>Employee Count</th><th>Description</th><th>Status</th></>
                  )}
                </tr>
              </thead>
              <tbody>
                {rows.map((d) => masters ? (
                  <tr key={d.id}>
                    <td><span className="font-mono text-sm bg-gray-100 px-2 py-0.5 rounded">{d.code}</span></td>
                    <td className="font-medium text-gray-900">{d.name}</td>
                    <td>{d.head_name || 'N/A'}</td>
                    <td>{d.head_employee_id || 'N/A'}</td>
                    <td>{d.employee_count}</td>
                    <td>{d.record_count}</td>
                    <td>{statusBadge(d.status)}</td>
                    <td>{d.created_at ? new Date(d.created_at).toLocaleDateString() : 'N/A'}</td>
                    <td>{d.updated_at ? new Date(d.updated_at).toLocaleDateString() : 'N/A'}</td>
                  </tr>
                ) : (
                  <tr key={d.id}>
                    <td className="font-medium text-gray-900">{d.name}</td>
                    <td><span className="font-mono text-sm bg-gray-100 px-2 py-0.5 rounded">{d.code}</span></td>
                    <td>{d.head_name || 'N/A'}</td>
                    <td>{d.employee_count}</td>
                    <td className="max-w-xs truncate" title={d.description || ''}>{d.description || 'N/A'}</td>
                    <td>{statusBadge(d.status)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pagination page={page} setPage={setPage} total={total} limit={limit} />
        </>
      )}
    </div>
  )
}

export default function Reports() {
  const [empStats, setEmpStats] = useState({ by_department: [], by_status: {} })
  const [deptData, setDeptData] = useState([])
  const [attSummary, setAttSummary] = useState({})
  const [attRows, setAttRows] = useState([])
  const [approvalReport, setApprovalReport] = useState({ by_status: {}, pending_approvals: 0, recent_approvals: [] })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [activeReport, setActiveReport] = useState('records')

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true)
        const response = await api.get('/dashboard/employee-statistics')
        setEmpStats(response.data.data || { by_department: [], by_status: {} })
        setDeptData(response.data.data?.by_department || [])
        try {
          const attRes = await api.get('/attendance/summary')
          setAttSummary(attRes.data.data || {})
        } catch { setAttSummary({}) }
        try {
          const attReportRes = await api.get('/attendance/report?limit=100')
          setAttRows(attReportRes.data.data?.data || [])
        } catch { setAttRows([]) }
        try {
          const apprRes = await api.get('/approvals/report')
          setApprovalReport(apprRes.data.data || { by_status: {}, pending_approvals: 0, recent_approvals: [] })
        } catch { /* keep defaults */ }
      } catch (err) {
        setError('Failed to load reports data')
      } finally {
        setLoading(false)
      }
    }
    fetchData()
  }, [])

  const statusData = Object.entries(empStats.by_status || {}).map(([name, value]) => ({
    name: name.charAt(0).toUpperCase() + name.slice(1),
    value,
  }))

  const exportCSV = (data, filename) => {
    const headers = Object.keys(data[0] || {}).join(',')
    const rows = data.map(row => Object.values(row).map(v => `"${v}"`).join(',')).join('\n')
    const csv = headers + '\n' + rows
    const blob = new Blob([csv], { type: 'text/csv' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    a.click()
    URL.revokeObjectURL(url)
  }

  const totalDepartments = deptData.length
  const totalEmployees = Object.values(empStats.by_status || {}).reduce((s, v) => s + v, 0)

  const reportCards = [
    { key: 'records', title: 'Records Report', desc: 'Institutional records & documents', icon: FileText },
    { key: 'employees', title: 'Employee Report', desc: 'Employee information & statistics', icon: Users },
    { key: 'departments', title: 'Department Report', desc: 'Departments, heads & distribution', icon: Building2 },
    { key: 'masters', title: 'Department Masters Report', desc: 'Department master registry data', icon: Landmark },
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
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Reports</h1>
        <p className="text-gray-500">Generate filtered reports and export them as PDF or Excel</p>
      </div>

      {error && (
        <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
      )}

      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        {reportCards.map((card) => (
          <button
            key={card.key}
            type="button"
            onClick={() => setActiveReport(card.key)}
            className={`card p-5 text-left transition-shadow hover:shadow-md ${activeReport === card.key ? 'ring-2 ring-primary-600' : ''}`}
            aria-pressed={activeReport === card.key}
          >
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-lg bg-primary-100 text-primary-700">
                <card.icon className="w-6 h-6" />
              </div>
              <div>
                <p className="font-semibold text-gray-900">{card.title}</p>
                <p className="text-sm text-gray-500">{card.desc}</p>
              </div>
            </div>
          </button>
        ))}
      </div>

      {activeReport === 'records' && <RecordsReportSection />}
      {activeReport === 'employees' && <EmployeesReportSection />}
      {activeReport === 'departments' && <DepartmentsReportSection />}
      {activeReport === 'masters' && <DepartmentsReportSection masters />}

      <div className="pt-2">
        <h2 className="text-lg font-semibold text-gray-900 flex items-center gap-2">
          <TrendingUp className="w-5 h-5 text-primary-700" /> Overview Analytics
        </h2>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div className="card p-5">
          <div className="flex items-center">
            <div className="p-3 bg-primary-100 rounded-lg">
              <Building2 className="w-6 h-6 text-primary-700" />
            </div>
            <div className="ml-4">
              <p className="text-sm font-medium text-gray-500">Departments</p>
              <p className="text-2xl font-bold text-gray-900">{totalDepartments}</p>
            </div>
          </div>
        </div>
        <div className="card p-5">
          <div className="flex items-center">
            <div className="p-3 bg-green-100 rounded-lg">
              <Users className="w-6 h-6 text-green-700" />
            </div>
            <div className="ml-4">
              <p className="text-sm font-medium text-gray-500">Total Employees</p>
              <p className="text-2xl font-bold text-gray-900">{totalEmployees}</p>
            </div>
          </div>
        </div>
        <div className="card p-5">
          <div className="flex items-center">
            <div className="p-3 bg-purple-100 rounded-lg">
              <FileText className="w-6 h-6 text-purple-700" />
            </div>
            <div className="ml-4">
              <p className="text-sm font-medium text-gray-500">Employee Status Groups</p>
              <p className="text-2xl font-bold text-gray-900">{statusData.length}</p>
            </div>
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="card p-5">
          <h3 className="text-lg font-semibold text-gray-900 mb-4">Employees by Department</h3>
          <div className="h-80">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={deptData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="name" />
                <YAxis allowDecimals={false} />
                <Tooltip />
                <Legend />
                <Bar dataKey="count" fill="#1e40af" name="Employees" />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>

        <div className="card p-5">
          <h3 className="text-lg font-semibold text-gray-900 mb-4">Employees by Status</h3>
          <div className="h-80">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={statusData}
                  cx="50%"
                  cy="50%"
                  labelLine={false}
                  label={({ name, percent }) => `${name}: ${(percent * 100).toFixed(0)}%`}
                  outerRadius={110}
                  fill="#8884d8"
                  dataKey="value"
                >
                  {statusData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip />
              </PieChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="card">
          <div className="p-5 border-b border-gray-100 flex items-center justify-between">
            <h2 className="text-lg font-semibold text-gray-900">Attendance Summary</h2>
            <button
              onClick={() => exportCSV(attRows.map(r => ({
                Date: r.attendance_date,
                Employee: r.employee?.full_name || '',
                Department: r.employee?.department || '',
                Status: r.status,
                'Check In': r.check_in || '',
                'Check Out': r.check_out || '',
                Hours: r.work_hours ?? '',
              })), 'attendance-report.csv')}
              className="btn btn-outline btn-sm"
            >
              <Download className="w-4 h-4 mr-2" />
              Export CSV
            </button>
          </div>
          <div className="p-5 space-y-3">
            {[
              { label: 'Total Records', value: attSummary.total ?? 0 },
              { label: 'Present', value: attSummary.present ?? 0 },
              { label: 'Absent', value: attSummary.absent ?? 0 },
              { label: 'Late', value: attSummary.late ?? 0 },
              { label: 'On Leave', value: attSummary.leave ?? 0 },
            ].map((row) => (
              <div key={row.label} className="flex items-center justify-between">
                <span className="text-sm text-gray-600">{row.label}</span>
                <span className="font-semibold text-gray-900">{row.value}</span>
              </div>
            ))}
            <div className="table-container pt-2">
              <table className="table">
                <thead><tr><th>Date</th><th>Employee</th><th>Status</th></tr></thead>
                <tbody>
                  {attRows.length > 0 ? attRows.slice(0, 5).map((r) => (
                    <tr key={r.id}>
                      <td>{r.attendance_date}</td>
                      <td>{r.employee?.full_name || '—'}</td>
                      <td>{r.status}</td>
                    </tr>
                  )) : (
                    <tr><td colSpan={3} className="text-center py-4 text-gray-500">No attendance data</td></tr>
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="p-5 border-b border-gray-100 flex items-center justify-between">
            <h2 className="text-lg font-semibold text-gray-900">Document Approvals</h2>
            <button
              onClick={() => exportCSV(Object.entries(approvalReport.by_status || {}).map(([status, count]) => ({ Status: status, Count: count })), 'approvals-report.csv')}
              className="btn btn-outline btn-sm"
            >
              <Download className="w-4 h-4 mr-2" />
              Export CSV
            </button>
          </div>
          <div className="p-5 space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-sm text-gray-600">Pending Approvals</span>
              <span className="font-semibold text-gray-900">{approvalReport.pending_approvals ?? 0}</span>
            </div>
            {Object.entries(approvalReport.by_status || {}).length > 0 ? (
              Object.entries(approvalReport.by_status).map(([status, count]) => (
                <div key={status} className="flex items-center justify-between">
                  <span className="text-sm text-gray-600">{status === 'under_review' ? 'Under Review' : status}</span>
                  <span className="font-semibold text-gray-900">{count}</span>
                </div>
              ))
            ) : (
              <p className="text-sm text-gray-500">No approval data available</p>
            )}
            <div className="pt-2">
              <h3 className="text-sm font-semibold text-gray-900 mb-2">Recent Approval Actions</h3>
              {approvalReport.recent_approvals?.length > 0 ? (
                <ul className="space-y-2">
                  {approvalReport.recent_approvals.slice(0, 5).map((entry) => (
                    <li key={entry.id} className="text-sm text-gray-600">
                      <span className="font-medium text-gray-900">{entry.action}</span> — {entry.record?.title || 'Document'} by {entry.actor?.full_name || '—'}
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="text-sm text-gray-500">No recent approval actions</p>
              )}
            </div>
          </div>
        </div>
      </div>

      <div className="card">
        <div className="p-5 border-b border-gray-100">
          <h2 className="text-lg font-semibold text-gray-900">Department Summary</h2>
        </div>
        <div className="p-5">
          <div className="table-container">
            <table className="table">
              <thead>
                <tr>
                  <th>Department</th>
                  <th>Code</th>
                  <th>Employees</th>
                </tr>
              </thead>
              <tbody>
                {deptData.length > 0 ? (
                  deptData.map((dept) => (
                    <tr key={dept.id}>
                      <td className="font-medium text-gray-900">{dept.name}</td>
                      <td><span className="font-mono text-sm bg-gray-100 px-2 py-0.5 rounded">{dept.code}</span></td>
                      <td>{dept.count}</td>
                    </tr>
                  ))
                ) : (
                  <tr><td colSpan={3} className="text-center py-8 text-gray-500">No department data available</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  )
}
