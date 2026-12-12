import { useState, useEffect, useMemo } from 'react'
import { Loader2, Save, Shield } from 'lucide-react'
import api from '../services/api'

function formatRoleName(name) {
  return name
    .toLowerCase()
    .split('_')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(' ')
}

function formatCategory(category) {
  return category
    .split('_')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(' ')
}

export default function Roles() {
  const [roles, setRoles] = useState([])
  const [permissions, setPermissions] = useState([])
  const [selected, setSelected] = useState({})
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [savingRoleID, setSavingRoleID] = useState(null)
  const [savedRoleID, setSavedRoleID] = useState(null)

  const fetchData = async () => {
    try {
      setLoading(true)
      setError('')
      const [rolesResponse, permissionsResponse] = await Promise.all([
        api.get('/roles'),
        api.get('/roles/permissions'),
      ])
      const fetchedRoles = rolesResponse.data.data || []
      const fetchedPermissions = permissionsResponse.data.data || []
      setRoles(fetchedRoles)
      setPermissions(fetchedPermissions)
      const initialSelected = {}
      fetchedRoles.forEach((role) => {
        initialSelected[role.id] = (role.permissions || []).map((perm) => perm.id)
      })
      setSelected(initialSelected)
    } catch (err) {
      setError('Failed to load roles and permissions')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
  }, [])

  const groupedPermissions = useMemo(() => {
    const groups = {}
    permissions.forEach((perm) => {
      const category = perm.category || 'other'
      if (!groups[category]) groups[category] = []
      groups[category].push(perm)
    })
    Object.keys(groups).forEach((category) => {
      groups[category].sort((a, b) => a.name.localeCompare(b.name))
    })
    return Object.keys(groups)
      .sort()
      .map((category) => ({ category, permissions: groups[category] }))
  }, [permissions])

  const togglePermission = (roleID, permissionID) => {
    setSavedRoleID(null)
    setSelected((prev) => {
      const current = prev[roleID] || []
      const next = current.includes(permissionID)
        ? current.filter((id) => id !== permissionID)
        : [...current, permissionID]
      return { ...prev, [roleID]: next }
    })
  }

  const handleSave = async (role) => {
    try {
      setSavingRoleID(role.id)
      setError('')
      await api.put(`/roles/${role.id}/permissions`, {
        permission_ids: selected[role.id] || [],
      })
      const rolesResponse = await api.get('/roles')
      setRoles(rolesResponse.data.data || [])
      setSavedRoleID(role.id)
    } catch (err) {
      const data = err.response?.data?.data
      setError((typeof data === 'string' && data) || err.response?.data?.message || 'Failed to update permissions')
      setSavedRoleID(null)
    } finally {
      setSavingRoleID(null)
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
          <h1 className="text-2xl font-bold text-gray-900">Roles &amp; Permissions</h1>
          <p className="text-gray-500">Manage permissions assigned to each role</p>
        </div>
      </div>

      {error && (
        <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
          {error}
        </div>
      )}

      {roles.map((role) => {
        const isSuperAdmin = role.name === 'SUPER_ADMIN'
        const roleSelected = selected[role.id] || []
        return (
          <div key={role.id} className="card">
            <div className="flex flex-col gap-2 border-b border-gray-100 p-4 sm:flex-row sm:items-center sm:justify-between">
              <div className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary-100">
                  <Shield className="h-5 w-5 text-primary-700" />
                </div>
                <div>
                  <h2 className="font-semibold text-gray-900">{formatRoleName(role.name)}</h2>
                  <p className="text-sm text-gray-500">{role.description}</p>
                </div>
              </div>
              <span className="badge badge-info w-fit">{roleSelected.length} permissions</span>
            </div>

            <div className="space-y-5 p-4">
              {isSuperAdmin && (
                <p className="text-sm text-gray-500">
                  Super Administrator permissions cannot be modified.
                </p>
              )}
              {groupedPermissions.map(({ category, permissions: categoryPermissions }) => (
                <div key={category}>
                  <h3 className="mb-2 text-xs font-medium uppercase tracking-wider text-gray-500">
                    {formatCategory(category)}
                  </h3>
                  <div className="grid grid-cols-1 gap-x-6 gap-y-2 sm:grid-cols-2 xl:grid-cols-3">
                    {categoryPermissions.map((perm) => (
                      <label
                        key={perm.id}
                        className={`flex items-start gap-2 text-sm ${isSuperAdmin ? 'text-gray-400' : 'text-gray-700'}`}
                      >
                        <input
                          type="checkbox"
                          className="mt-0.5 h-4 w-4 shrink-0 accent-primary-700"
                          checked={roleSelected.includes(perm.id)}
                          disabled={isSuperAdmin}
                          onChange={() => togglePermission(role.id, perm.id)}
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

            {!isSuperAdmin && (
              <div className="flex items-center gap-3 border-t border-gray-100 px-4 py-3">
                <button
                  onClick={() => handleSave(role)}
                  disabled={savingRoleID === role.id}
                  className="btn btn-primary"
                >
                  {savingRoleID === role.id ? (
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  ) : (
                    <Save className="mr-2 h-4 w-4" />
                  )}
                  Save Permissions
                </button>
                {savedRoleID === role.id && (
                  <span className="text-sm text-green-700">Permissions updated</span>
                )}
              </div>
            )}
          </div>
        )
      })}
    </div>
  )
}
