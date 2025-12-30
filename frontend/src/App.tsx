import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuthStore } from '@/store/authStore'
import { ReactNode } from 'react'

import LoginPage from '@/pages/auth/LoginPage'
import CallbackPage from '@/pages/auth/CallbackPage'
import FeedPage from '@/pages/feed/FeedPage'
import CreatePackagePage from '@/pages/package/CreatePackagePage'
import PackageDetailPage from '@/pages/package/PackageDetailPage'
import MyPackagesPage from '@/pages/package/MyPackagesPage'
import ReceivedFeedbackPage from '@/pages/profile/ReceivedFeedbackPage'
import GivenFeedbackPage from '@/pages/profile/GivenFeedbackPage'
import SettingsPage from '@/pages/profile/SettingsPage'

interface ProtectedRouteProps {
  children: ReactNode
}

function ProtectedRoute({ children }: ProtectedRouteProps) {
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated)

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />
  }

  return <>{children}</>
}

function PublicOnlyRoute({ children }: ProtectedRouteProps) {
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated)

  if (isAuthenticated) {
    return <Navigate to="/feed" replace />
  }

  return <>{children}</>
}

function App() {
  return (
    <Routes>
      {/* Public routes */}
      <Route
        path="/login"
        element={
          <PublicOnlyRoute>
            <LoginPage />
          </PublicOnlyRoute>
        }
      />
      <Route path="/auth/callback" element={<CallbackPage />} />

      {/* Protected routes */}
      <Route
        path="/feed"
        element={
          <ProtectedRoute>
            <FeedPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/packages/new"
        element={
          <ProtectedRoute>
            <CreatePackagePage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/packages/:id"
        element={
          <ProtectedRoute>
            <PackageDetailPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/my-packages"
        element={
          <ProtectedRoute>
            <MyPackagesPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/feedback/received"
        element={
          <ProtectedRoute>
            <ReceivedFeedbackPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/feedback/given"
        element={
          <ProtectedRoute>
            <GivenFeedbackPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/settings"
        element={
          <ProtectedRoute>
            <SettingsPage />
          </ProtectedRoute>
        }
      />

      {/* Default redirects */}
      <Route path="/" element={<Navigate to="/feed" replace />} />
      <Route path="*" element={<Navigate to="/feed" replace />} />
    </Routes>
  )
}

export default App
