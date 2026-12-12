import { useState, useEffect } from 'react'
import {
  User, Mail, Lock, Save, Loader2, Eye, EyeOff, Camera, Trash2, Upload
} from 'lucide-react'
import { useAuth } from '../context/AuthContext'
import api from '../services/api'
import Avatar from '../components/Avatar'

const AVATAR_MAX_BYTES = 10 * 1024 * 1024
const AVATAR_TYPES = ['image/jpeg', 'image/png', 'image/webp']

export default function Profile() {
  const { user, changePassword, refreshUser } = useAuth()
  const [activeTab, setActiveTab] = useState('profile')
  const [profileData, setProfileData] = useState({
    full_name: user?.full_name || '',
    email: user?.email || '',
    username: user?.username || '',
  })
  const [passwordData, setPasswordData] = useState({
    current_password: '',
    new_password: '',
    confirm_password: '',
  })
  const [showCurrent, setShowCurrent] = useState(false)
  const [showNew, setShowNew] = useState(false)
  const [showConfirm, setShowConfirm] = useState(false)
  const [profileError, setProfileError] = useState('')
  const [profileSuccess, setProfileSuccess] = useState('')
  const [passwordError, setPasswordError] = useState('')
  const [passwordSuccess, setPasswordSuccess] = useState('')
  const [saving, setSaving] = useState(false)
  const [avatarFile, setAvatarFile] = useState(null)
  const [avatarPreview, setAvatarPreview] = useState('')
  const [avatarError, setAvatarError] = useState('')
  const [avatarSuccess, setAvatarSuccess] = useState('')
  const [avatarBusy, setAvatarBusy] = useState(false)
  const [uploadProgress, setUploadProgress] = useState(0)

  useEffect(() => {
    return () => { if (avatarPreview) URL.revokeObjectURL(avatarPreview) }
  }, [avatarPreview])

  const handleAvatarSelect = (e) => {
    const file = e.target.files?.[0]
    setAvatarError(''); setAvatarSuccess('')
    if (!file) return
    if (!AVATAR_TYPES.includes(file.type)) {
      setAvatarError('Invalid file type. Please choose a JPEG, PNG or WebP image.')
      e.target.value = ''
      return
    }
    if (file.size > AVATAR_MAX_BYTES) {
      setAvatarError('Profile picture exceeds the maximum size of 10 MB.')
      e.target.value = ''
      return
    }
    setAvatarFile(file)
    setAvatarPreview(URL.createObjectURL(file))
  }

  const handleAvatarUpload = async () => {
    if (!avatarFile) return
    setAvatarBusy(true); setAvatarError(''); setAvatarSuccess(''); setUploadProgress(0)
    try {
      const formData = new FormData()
      formData.append('file', avatarFile)
      await api.post('/users/me/profile-picture', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
        onUploadProgress: (evt) => {
          if (evt.total) setUploadProgress(Math.round((evt.loaded / evt.total) * 100))
        },
      })
      await refreshUser()
      setAvatarFile(null)
      setAvatarPreview('')
      setAvatarSuccess('Profile picture updated successfully.')
    } catch (err) {
      const data = err.response?.data?.data
      setAvatarError((typeof data === 'string' && data) || err.response?.data?.message || 'Failed to upload profile picture')
    } finally {
      setAvatarBusy(false)
      setUploadProgress(0)
    }
  }

  const handleAvatarRemove = async () => {
    if (!window.confirm('Remove your profile picture? A default avatar will be shown instead.')) return
    setAvatarBusy(true); setAvatarError(''); setAvatarSuccess('')
    try {
      await api.delete('/users/me/profile-picture')
      await refreshUser()
      setAvatarFile(null)
      setAvatarPreview('')
      setAvatarSuccess('Profile picture removed.')
    } catch (err) {
      const data = err.response?.data?.data
      setAvatarError((typeof data === 'string' && data) || err.response?.data?.message || 'Failed to remove profile picture')
    } finally {
      setAvatarBusy(false)
    }
  }

  const handleProfileSubmit = async (e) => {
    e.preventDefault()
    setSaving(true)
    setProfileError('')
    setProfileSuccess('')
    try {
      await api.put(`/users/${user.id}`, {
        full_name: profileData.full_name,
        email: profileData.email,
      })
      await refreshUser()
      setProfileSuccess('Profile updated successfully')
    } catch (err) {
      const data = err.response?.data?.data
      setProfileError((typeof data === 'string' && data) || err.response?.data?.message || 'Failed to update profile')
    } finally {
      setSaving(false)
    }
  }

  const handlePasswordSubmit = async (e) => {
    e.preventDefault()
    setSaving(true)
    setPasswordError('')
    setPasswordSuccess('')
    try {
      await changePassword(passwordData.current_password, passwordData.new_password, passwordData.confirm_password)
      setPasswordSuccess('Password changed successfully')
      setPasswordData({ current_password: '', new_password: '', confirm_password: '' })
    } catch (err) {
      const data = err.response?.data?.data
      setPasswordError((typeof data === 'string' && data) || err.response?.data?.message || 'Failed to change password')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6 max-w-3xl">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Profile Settings</h1>
        <p className="text-gray-500">Manage your account settings and preferences</p>
      </div>

      <div className="card">
        <div className="border-b border-gray-100">
          <nav className="flex -mb-px" aria-label="Profile tabs">
            <button
              onClick={() => setActiveTab('profile')}
              className={`px-6 py-4 border-b-2 font-medium text-sm transition-colors ${
                activeTab === 'profile'
                  ? 'border-primary-600 text-primary-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              }`}
            >
              Profile Information
            </button>
            <button
              onClick={() => setActiveTab('password')}
              className={`px-6 py-4 border-b-2 font-medium text-sm transition-colors ${
                activeTab === 'password'
                  ? 'border-primary-600 text-primary-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              }`}
            >
              Change Password
            </button>
          </nav>
        </div>

        <div className="p-6">
          {activeTab === 'profile' && (
            <form onSubmit={handleProfileSubmit} className="space-y-5">
              {profileError && (
                <div className="p-3 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">
                  {profileError}
                </div>
              )}
              {profileSuccess && (
                <div className="p-3 bg-green-50 border border-green-200 rounded-lg text-green-700 text-sm">
                  {profileSuccess}
                </div>
              )}

              {avatarError && (
                <div className="p-3 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">
                  {avatarError}
                </div>
              )}
              {avatarSuccess && (
                <div className="p-3 bg-green-50 border border-green-200 rounded-lg text-green-700 text-sm">
                  {avatarSuccess}
                </div>
              )}

              <div className="flex flex-col items-start gap-4 border-b border-gray-100 pb-5 sm:flex-row sm:items-center">
                {avatarPreview ? (
                  <img src={avatarPreview} alt="Profile picture preview" className="h-24 w-24 rounded-full object-cover shrink-0" />
                ) : (
                  <Avatar user={user} className="h-24 w-24" textClassName="text-3xl" />
                )}
                <div className="space-y-2">
                  <p className="text-sm font-medium text-gray-900">Profile Picture</p>
                  <p className="text-xs text-gray-500">JPEG, PNG or WebP. Max 10 MB. {avatarPreview ? 'Preview shown — save to apply.' : ''}</p>
                  <div className="flex flex-wrap gap-2">
                    <label htmlFor="profile-picture-input" className="btn btn-outline btn-sm cursor-pointer">
                      <Camera className="w-4 h-4 mr-2" /> Choose Picture
                    </label>
                    <input
                      id="profile-picture-input"
                      type="file"
                      accept="image/jpeg,image/png,image/webp,.jpg,.jpeg,.png,.webp"
                      className="hidden"
                      onChange={handleAvatarSelect}
                    />
                    {avatarPreview && (
                      <button type="button" onClick={handleAvatarUpload} disabled={avatarBusy} className="btn btn-primary btn-sm">
                        {avatarBusy ? <Loader2 className="w-4 h-4 mr-2 animate-spin" /> : <Upload className="w-4 h-4 mr-2" />}
                        Save Picture
                      </button>
                    )}
                    {user?.profile_picture_url && !avatarPreview && (
                      <button type="button" onClick={handleAvatarRemove} disabled={avatarBusy} className="btn btn-outline btn-sm text-red-600 hover:text-red-700">
                        <Trash2 className="w-4 h-4 mr-2" /> Remove Picture
                      </button>
                    )}
                    {avatarPreview && (
                      <button
                        type="button"
                        disabled={avatarBusy}
                        onClick={() => { setAvatarFile(null); setAvatarPreview('') }}
                        className="btn btn-outline btn-sm"
                      >
                        Cancel Preview
                      </button>
                    )}
                  </div>
                  {avatarBusy && avatarFile && (
                    <div className="h-2 w-56 overflow-hidden rounded-full bg-gray-200" role="progressbar" aria-valuenow={uploadProgress} aria-valuemin={0} aria-valuemax={100}>
                      <div className="h-full bg-primary-600 transition-all" style={{ width: `${uploadProgress}%` }} />
                    </div>
                  )}
                </div>
              </div>

              <div>
                <label htmlFor="full_name" className="label">Full Name</label>
                <input
                  id="full_name"
                  type="text"
                  value={profileData.full_name}
                  onChange={(e) => setProfileData({ ...profileData, full_name: e.target.value })}
                  className="input"
                  required
                />
              </div>

              <div>
                <label htmlFor="username" className="label">Username</label>
                <input
                  id="username"
                  type="text"
                  value={profileData.username}
                  className="input bg-gray-50"
                  disabled
                />
                <p className="text-xs text-gray-500 mt-1">Username cannot be changed</p>
              </div>

              <div>
                <label htmlFor="email" className="label">Email Address</label>
                <input
                  id="email"
                  type="email"
                  value={profileData.email}
                  onChange={(e) => setProfileData({ ...profileData, email: e.target.value })}
                  className="input"
                  required
                />
              </div>

              <div className="pt-4 border-t border-gray-100">
                <h3 className="text-sm font-medium text-gray-900 mb-3">Account Information</h3>
                <dl className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
                  <div>
                    <dt className="text-gray-500">Role</dt>
                    <dd className="font-medium text-gray-900 capitalize">{user?.role_name?.toLowerCase().replace('_', ' ')}</dd>
                  </div>
                  <div>
                    <dt className="text-gray-500">Status</dt>
                    <dd className="font-medium text-gray-900">{user?.is_active ? 'Active' : 'Inactive'}</dd>
                  </div>
                  <div>
                    <dt className="text-gray-500">Member Since</dt>
                    <dd className="font-medium text-gray-900">{user?.created_at ? new Date(user.created_at).toLocaleDateString() : 'N/A'}</dd>
                  </div>
                  <div>
                    <dt className="text-gray-500">Last Login</dt>
                    <dd className="font-medium text-gray-900">{user?.last_login ? new Date(user.last_login).toLocaleString() : 'Never'}</dd>
                  </div>
                </dl>
              </div>

              <button type="submit" className="btn btn-primary" disabled={saving}>
                {saving ? (
                  <span className="flex items-center justify-center">
                    <Loader2 className="w-4 h-4 animate-spin mr-2" />
                    Saving...
                  </span>
                ) : (
                  <span className="flex items-center justify-center">
                    <Save className="w-4 h-4 mr-2" />
                    Save Changes
                  </span>
                )}
              </button>
            </form>
          )}

          {activeTab === 'password' && (
            <form onSubmit={handlePasswordSubmit} className="space-y-5">
              {passwordError && (
                <div className="p-3 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">
                  {passwordError}
                </div>
              )}
              {passwordSuccess && (
                <div className="p-3 bg-green-50 border border-green-200 rounded-lg text-green-700 text-sm">
                  {passwordSuccess}
                </div>
              )}

              <div>
                <label htmlFor="current_password" className="label">Current Password</label>
                <div className="relative">
                  <input
                    id="current_password"
                    type={showCurrent ? 'text' : 'password'}
                    value={passwordData.current_password}
                    onChange={(e) => setPasswordData({ ...passwordData, current_password: e.target.value })}
                    className="input pr-10"
                    required
                    autoComplete="current-password"
                  />
                  <button
                    type="button"
                    onClick={() => setShowCurrent(!showCurrent)}
                    className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
                  >
                    {showCurrent ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
                  </button>
                </div>
              </div>

              <div>
                <label htmlFor="new_password" className="label">New Password</label>
                <div className="relative">
                  <input
                    id="new_password"
                    type={showNew ? 'text' : 'password'}
                    value={passwordData.new_password}
                    onChange={(e) => setPasswordData({ ...passwordData, new_password: e.target.value })}
                    className="input pr-10"
                    required
                    autoComplete="new-password"
                    minLength={6}
                  />
                  <button
                    type="button"
                    onClick={() => setShowNew(!showNew)}
                    className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
                  >
                    {showNew ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
                  </button>
                </div>
                <p className="text-xs text-gray-500 mt-1">Must be at least 6 characters</p>
              </div>

              <div>
                <label htmlFor="confirm_password" className="label">Confirm New Password</label>
                <div className="relative">
                  <input
                    id="confirm_password"
                    type={showConfirm ? 'text' : 'password'}
                    value={passwordData.confirm_password}
                    onChange={(e) => setPasswordData({ ...passwordData, confirm_password: e.target.value })}
                    className="input pr-10"
                    required
                    autoComplete="new-password"
                  />
                  <button
                    type="button"
                    onClick={() => setShowConfirm(!showConfirm)}
                    className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
                  >
                    {showConfirm ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
                  </button>
                </div>
              </div>

              <button type="submit" className="btn btn-primary" disabled={saving}>
                {saving ? (
                  <span className="flex items-center justify-center">
                    <Loader2 className="w-4 h-4 animate-spin mr-2" />
                    Changing...
                  </span>
                ) : (
                  <span className="flex items-center justify-center">
                    <Lock className="w-4 h-4 mr-2" />
                    Change Password
                  </span>
                )}
              </button>
            </form>
          )}
        </div>
      </div>
    </div>
  )
}