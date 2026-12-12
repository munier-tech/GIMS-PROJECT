import { useState, useEffect } from 'react'
import { Loader2, Upload, Save, Building2 } from 'lucide-react'
import api from '../services/api'

const getErrorMessage = (err, fallback) => {
  const data = err.response?.data?.data
  if (typeof data === 'string' && data) return data
  return err.response?.data?.message || err.response?.data?.error || fallback
}

export default function Settings() {
  const [form, setForm] = useState({
    institution_name: '', tagline: '', contact_email: '', contact_phone: '', address: '',
  })
  const [hasLogo, setHasLogo] = useState(false)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [logoFile, setLogoFile] = useState(null)

  useEffect(() => {
    const fetchSettings = async () => {
      try {
        const response = await api.get('/settings')
        const data = response.data.data || {}
        setForm({
          institution_name: data.institution_name || '',
          tagline: data.tagline || '',
          contact_email: data.contact_email || '',
          contact_phone: data.contact_phone || '',
          address: data.address || '',
        })
        setHasLogo(!!data.has_logo)
      } catch {
        setError('Failed to load settings')
      } finally {
        setLoading(false)
      }
    }
    fetchSettings()
  }, [])

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSaving(true); setError(''); setSuccess('')
    try {
      const response = await api.put('/settings', form)
      const data = response.data.data || {}
      setHasLogo(!!data.has_logo)
      setSuccess('Settings updated successfully. Changes are visible on the login page.')
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to update settings'))
    } finally {
      setSaving(false)
    }
  }

  const handleLogoUpload = async (e) => {
    e.preventDefault()
    if (!logoFile) {
      setError('Please choose a logo file first.')
      return
    }
    setUploading(true); setError(''); setSuccess('')
    try {
      const formData = new FormData()
      formData.append('file', logoFile)
      await api.post('/settings/logo', formData, { headers: { 'Content-Type': 'multipart/form-data' } })
      setHasLogo(true)
      setLogoFile(null)
      setSuccess('Logo uploaded successfully.')
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to upload logo'))
    } finally {
      setUploading(false)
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
    <div className="space-y-6 max-w-3xl">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">System Settings</h1>
        <p className="text-gray-500">Configure institution branding and contact information</p>
      </div>

      {error && <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}
      {success && <div className="rounded-lg bg-green-50 px-4 py-3 text-sm text-green-700">{success}</div>}

      <div className="card p-6">
        <div className="flex items-center gap-4 mb-6">
          {hasLogo ? (
            <img src="/api/v1/settings/logo" alt="Institution logo" className="h-16 w-16 rounded-xl border border-gray-200 object-contain bg-white p-1" />
          ) : (
            <div className="flex h-16 w-16 items-center justify-center rounded-xl bg-primary-700">
              <Building2 className="w-8 h-8 text-white" />
            </div>
          )}
          <div>
            <p className="font-medium text-gray-900">{form.institution_name || 'Government Institutional Management System'}</p>
            <p className="text-sm text-gray-500">{hasLogo ? 'Custom logo is active.' : 'Default logo is in use.'}</p>
          </div>
        </div>

        <form onSubmit={handleLogoUpload} className="space-y-3 border-b border-gray-100 pb-6 mb-6">
          <div>
            <label htmlFor="settings-logo" className="label">Institution Logo</label>
            <input
              id="settings-logo"
              type="file"
              accept=".png,.jpg,.jpeg,.gif,.svg,.webp"
              onChange={(e) => setLogoFile(e.target.files?.[0] || null)}
              className="input"
            />
            <p className="text-xs text-gray-500 mt-1">PNG, JPG, GIF, SVG or WebP. Max 10 MB.</p>
          </div>
          <button type="submit" disabled={uploading || !logoFile} className="btn btn-outline">
            {uploading ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : <Upload className="mr-2 h-4 w-4" />}
            Upload Logo
          </button>
        </form>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label htmlFor="settings-name" className="label">Institution Name</label>
            <input id="settings-name" type="text" value={form.institution_name} onChange={(e) => setForm({ ...form, institution_name: e.target.value })} className="input" placeholder="Government Institutional Management System" />
          </div>
          <div>
            <label htmlFor="settings-tagline" className="label">Tagline</label>
            <input id="settings-tagline" type="text" value={form.tagline} onChange={(e) => setForm({ ...form, tagline: e.target.value })} className="input" placeholder="e.g. Serving institutions with integrity" />
          </div>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label htmlFor="settings-email" className="label">Contact Email</label>
              <input id="settings-email" type="email" value={form.contact_email} onChange={(e) => setForm({ ...form, contact_email: e.target.value })} className="input" />
            </div>
            <div>
              <label htmlFor="settings-phone" className="label">Contact Phone</label>
              <input id="settings-phone" type="text" value={form.contact_phone} onChange={(e) => setForm({ ...form, contact_phone: e.target.value })} className="input" />
            </div>
          </div>
          <div>
            <label htmlFor="settings-address" className="label">Address</label>
            <textarea id="settings-address" value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} className="input" rows={3} />
          </div>
          <div className="flex justify-end">
            <button type="submit" disabled={saving} className="btn btn-primary">
              {saving ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : <Save className="mr-2 h-4 h-4 w-4" />}
              Save Settings
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
