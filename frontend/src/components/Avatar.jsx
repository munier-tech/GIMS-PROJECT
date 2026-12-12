import { useState } from 'react'

export default function Avatar({ user, className = 'h-10 w-10', textClassName = 'text-sm' }) {
  const [failed, setFailed] = useState(false)
  const url = user?.profile_picture_url
  const name = user?.full_name || user?.username || 'U'
  if (url && !failed) {
    const cacheBust = user.updated_at ? `?v=${encodeURIComponent(user.updated_at)}` : ''
    return (
      <img
        src={`${url}${cacheBust}`}
        alt={`${name} profile picture`}
        className={`${className} rounded-full object-cover shrink-0`}
        onError={() => setFailed(true)}
      />
    )
  }
  return (
    <div className={`${className} bg-primary-100 rounded-full flex items-center justify-center shrink-0`} aria-hidden="true">
      <span className={`text-primary-700 font-medium ${textClassName}`}>{name.charAt(0).toUpperCase()}</span>
    </div>
  )
}
