import React, { createContext, useContext, useState } from 'react';
import { isAuthenticated } from './auth';

interface AuthContextValue {
  authenticated: boolean;
  setAuthenticated: (v: boolean) => void;
}

const AuthContext = createContext<AuthContextValue>({
  authenticated: false,
  setAuthenticated: () => {},
});

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [authenticated, setAuthenticated] = useState(isAuthenticated);
  return (
    <AuthContext.Provider value={{ authenticated, setAuthenticated }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}

