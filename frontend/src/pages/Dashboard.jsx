import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  Users, Building2, UserCog, FileText, TrendingUp, UserMinus, UserPlus,
  Activity, Loader2, Clock, CheckCircle2, Bell
} from 'lucide-react'
import api from '../services/api'
import { formatDistanceToNow } from 'date-fns'
import {
  BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend,
  PieChart, Pie, Cell, ResponsiveContainer
} from 'recharts'

const COLORS = ['#1e40af', '#059669', '#7c3aed', '#ea580c', '#dc2626', '#0891b2', '#65a30d', '#9333ea']

const actionBadges = {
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

const statCards = [
  { name: 'Total Employees', key: 'total_employees', icon: Users, color: 'bg-blue-500', iconBg: 'bg-blue-100 text-blue-600' },
  { name: 'Total Departments', key: 'total_departments', icon: Building2, color: 'bg-green-500', iconBg: 'bg-green-100 text-green-600' },
  { name: 'Total Users', key: 'total_users', icon: UserCog, color: 'bg-purple-500', iconBg: 'bg-purple-100 text-purple-600' },
  { name: 'Total Records', key: 'total_records', icon: FileText, color: 'bg-orange-500', iconBg: 'bg-orange-100 text-orange-600' },
  { name: 'Active Employees', key: 'active_employees', icon: TrendingUp, color: 'bg-emerald-500', iconBg: 'bg-emerald-100 text-emerald-600' },
  { name: 'Inactive Employees', key: 'inactive_employees', icon: UserMinus, color: 'bg-red-500', iconBg: 'bg-red-100 text-red-600' },
  { name: 'Attendance Today', key: 'today_attendance', icon: Clock, color: 'bg-cyan-500', iconBg: 'bg-cyan-100 text-cyan-600' },
  { name: 'Pending Approvals', key: 'pending_approvals', icon: CheckCircle2, color: 'bg-amber-500', iconBg: 'bg-amber-100 text-amber-600' },
  { name: 'Unread Notifications', key: 'unread_notifications', icon: Bell, color: 'bg-rose-500', iconBg: 'bg-rose-100 text-rose-600' },
]

export default function Dashboard() {
  const navigate = useNavigate()
  const [summary, setSummary] = useState({})
  const [empStats, setEmpStats] = useState({ by_department: [], by_status: {} })
  const [recentActivities, setRecentActivities] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true)
        const [summaryRes, statsRes, activitiesRes] = await Promise.all([
          api.get('/dashboard/summary'),
          api.get('/dashboard/employee-statistics'),
          api.get('/dashboard/recent-activities?limit=10'),
        ])
        setSummary(summaryRes.data.data || {})
        setEmpStats(statsRes.data.data || { by_department: [], by_status: {} })
        setRecentActivities(activitiesRes.data.data || [])
      } catch (err) {
        setError('Failed to load dashboard data')
        console.error(err)
      } finally {
        setLoading(false)
      }
    }
    fetchData()
  }, [])

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-primary-600" />
      </div>
    )
  }

  if (error) {
    return (
      <div className="card p-6 text-center">
        <p className="text-red-600">{error}</p>
      </div>
    )
  }

  const actionIcons = {
    CREATE: 'text-green-600',
    UPDATE: 'text-blue-600',
    DELETE: 'text-red-600',
    LOGIN: 'text-purple-600',
    LOGOUT: 'text-gray-600',
    ACTIVATE: 'text-emerald-600',
    DEACTIVATE: 'text-orange-600',
    ASSIGN_ROLE: 'text-indigo-600',
    CHANGE_PASSWORD: 'text-yellow-600',
  }

  const entityIcons = {
    user: UserCog,
    employee: Users,
    department: Building2,
    record: FileText,
  }

  const statusData = Object.entries(empStats.by_status || {}).map(([name, value]) => ({
    name: name.charAt(0).toUpperCase() + name.slice(1),
    value,
  }))

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>
          <p className="text-gray-500">Overview of your institutional management system</p>
        </div>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-3 gap-4">
        {statCards.map((stat) => {
          const Icon = stat.icon
          const value = summary[stat.key] || 0
          return (
            <div key={stat.key} className="card p-5 hover:shadow-md transition-shadow">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm font-medium text-gray-500">{stat.name}</p>
                  <p className="text-2xl font-bold text-gray-900 mt-1">{value}</p>
                </div>
                <div className={`p-3 rounded-xl ${stat.iconBg}`}>
                  <Icon className="w-6 h-6" />
                </div>
              </div>
            </div>
          )
        })}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="card">
          <div className="p-5 border-b border-gray-100">
            <h2 className="text-lg font-semibold text-gray-900">Employees by Department</h2>
          </div>
          <div className="p-5 h-64">
            {empStats.by_department?.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={empStats.by_department} layout="vertical">
                  <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
                  <XAxis type="number" tick={{ fill: '#64748b', fontSize: 12 }} />
                  <YAxis dataKey="name" type="category" width={120} tick={{ fill: '#64748b', fontSize: 12 }} />
                  <Tooltip
                    contentStyle={{ backgroundColor: 'white', border: '1px solid #e5e7eb', borderRadius: '8px' }}
                    labelStyle={{ color: '#1e293b' }}
                  />
                  <Legend />
                  <Bar dataKey="count" fill="#1e40af" radius={[0, 4, 4, 0]} maxBarSize={40} />
                </BarChart>
              </ResponsiveContainer>
            ) : (
              <div className="h-full flex items-center justify-center text-gray-500">
                No department data available
              </div>
            )}
          </div>
        </div>

        <div className="card">
          <div className="p-5 border-b border-gray-100">
            <h2 className="text-lg font-semibold text-gray-900">Employee Status Distribution</h2>
          </div>
          <div className="p-5 h-64">
            {statusData.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={statusData}
                    cx="50%"
                    cy="50%"
                    innerRadius={50}
                    outerRadius={85}
                    paddingAngle={2}
                    dataKey="value"
                    nameKey="name"
                    label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}
                    labelLine={false}
                  >
                    {statusData.map((_, index) => (
                      <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip
                    contentStyle={{ backgroundColor: 'white', border: '1px solid #e5e7eb', borderRadius: '8px' }}
                    formatter={(value) => [value, 'Employees']}
                  />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            ) : (
              <div className="h-full flex items-center justify-center text-gray-500">
                No status data available
              </div>
            )}
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="card lg:col-span-2">
          <div className="p-5 border-b border-gray-100 flex items-center justify-between">
            <h2 className="text-lg font-semibold text-gray-900">Recent Activities</h2>
          </div>
          <div className="divide-y divide-gray-100">
            {recentActivities.length > 0 ? (
              recentActivities.map((activity) => {
                const EntityIcon = entityIcons[activity.entity_type] || Activity
                const actionColor = actionIcons[activity.action] || 'text-gray-600'
                return (
                  <div key={activity.id} className="p-4 hover:bg-gray-50 flex items-start space-x-3">
                    <div className={`p-2 rounded-lg bg-gray-100 ${actionColor}`}>
                      <EntityIcon className="w-4 h-4" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-gray-900">{activity.description}</p>
                      <p className="text-xs text-gray-500 capitalize">
                        {activity.entity_type} • {formatDistanceToNow(new Date(activity.created_at), { addSuffix: true })}
                      </p>
                    </div>
                    <span className={`badge ${actionBadges[activity.action] || 'badge-gray'}`}>
                      {activity.action}
                    </span>
                  </div>
                )
              })
            ) : (
              <div className="p-6 text-center text-gray-500">No recent activities</div>
            )}
          </div>
        </div>

        <div className="card">
          <div className="p-5 border-b border-gray-100">
            <h2 className="text-lg font-semibold text-gray-900">Quick Actions</h2>
          </div>
          <div className="p-5 space-y-3">
            <button type="button" className="btn btn-outline w-full justify-start" onClick={() => navigate('/employees')}>
              <UserPlus className="w-4 h-4 mr-2" />
              Add Employee
            </button>
            <button type="button" className="btn btn-outline w-full justify-start" onClick={() => navigate('/departments')}>
              <Building2 className="w-4 h-4 mr-2" />
              Add Department
            </button>
            <button type="button" className="btn btn-outline w-full justify-start" onClick={() => navigate('/records')}>
              <FileText className="w-4 h-4 mr-2" />
              Create Record
            </button>
            <button type="button" className="btn btn-outline w-full justify-start" onClick={() => navigate('/users')}>
              <UserCog className="w-4 h-4 mr-2" />
              Manage Users
            </button>
            <button type="button" className="btn btn-outline w-full justify-start" onClick={() => navigate('/attendance')}>
              <Clock className="w-4 h-4 mr-2" />
              Attendance
            </button>
            <button type="button" className="btn btn-outline w-full justify-start" onClick={() => navigate('/approvals')}>
              <CheckCircle2 className="w-4 h-4 mr-2" />
              Document Approvals
            </button>
            <button type="button" className="btn btn-outline w-full justify-start" onClick={() => navigate('/notifications')}>
              <Bell className="w-4 h-4 mr-2" />
              Notifications
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}