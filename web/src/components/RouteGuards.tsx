import type { ReactNode } from 'react';
import { Navigate } from 'react-router-dom';
import { useAuth } from '../auth/useAuth';

interface RouteGuardProps {
  children: ReactNode;
}

function AuthLoading() {
  return <div className="auth-loading">Проверяем авторизацию...</div>;
}

export function ProtectedRoute({ children }: RouteGuardProps) {
  const { user, isLoading } = useAuth();
  if (isLoading) return <AuthLoading />;
  if (!user) return <Navigate to="/login" replace />;
  return children;
}

export function PublicOnlyRoute({ children }: RouteGuardProps) {
  const { user, isLoading } = useAuth();
  if (isLoading) return <AuthLoading />;
  if (user) return <Navigate to="/" replace />;
  return children;
}
