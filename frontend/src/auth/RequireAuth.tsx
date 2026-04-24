import { Navigate } from 'react-router-dom';
import { useAuth } from './AuthContext';

interface Props {
  children: React.ReactNode;
}

export function RequireAuth({ children }: Props) {
  const { authenticated } = useAuth();
  if (!authenticated) {
    return <Navigate to="/sign-in" replace />;
  }
  return <>{children}</>;
}

