import React from 'react';
import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { ShieldAlert } from 'lucide-react';
import { useAuthStore } from '../store/authStore';
import type { UserRole } from '../types/api';

interface ProtectedRouteProps {
  allowedRoles?: UserRole[];
  menuKey?: string;
  children?: React.ReactNode;
}

export const ProtectedRoute: React.FC<ProtectedRouteProps> = ({
  allowedRoles,
  menuKey,
  children,
}) => {
  const { isAuthenticated, user, allowedMenus, isLoading } = useAuthStore();
  const location = useLocation();

  if (isLoading || (isAuthenticated && !user)) {
    return (
      <div className="flex min-h-[60vh] items-center justify-center">
        <div className="veylix-card px-8 py-6 text-center">
          <div className="mx-auto mb-3 h-8 w-8 animate-spin rounded-full border-3 border-[#E4DEC9] border-t-[#D9A404]" />
          <p className="text-sm font-medium text-[#6F685A]">Memverifikasi sesi Syariah...</p>
        </div>
      </div>
    );
  }

  if (!isAuthenticated || !user) {
    return <Navigate to="/login" state={{ from: location }} replace />;
  }

  const hasDynamicAccess =
    menuKey && Array.isArray(allowedMenus)
      ? allowedMenus.includes(menuKey)
      : !allowedRoles || allowedRoles.length === 0 || allowedRoles.includes(user.role);

  if (!hasDynamicAccess) {
    return (
      <div className="mx-auto max-w-lg py-12">
        <div className="veylix-card p-8 text-center">
          <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-[#FCE8DF] text-[#9E4221]">
            <ShieldAlert className="h-7 w-7" />
          </div>
          <h2 className="text-xl font-bold text-[#2A261E]">Akses Dibatasi (RBAC Guard)</h2>
          <p className="mt-2 text-sm text-[#6F685A]">
            Peran akun Anda (<span className="font-semibold uppercase">{user.role}</span>) tidak memiliki otorisasi untuk membuka halaman ini.
          </p>
        </div>
      </div>
    );
  }

  return children ? <>{children}</> : <Outlet />;
};
