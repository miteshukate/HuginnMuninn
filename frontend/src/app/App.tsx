import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider } from '../auth/AuthContext';
import { RequireAuth } from '../auth/RequireAuth';
import SignInPage from '../routes/SignInPage';
import FolderPage from '../routes/FolderPage';
import DocumentDetailPage from '../routes/DocumentDetailPage';
import SearchPage from '../routes/SearchPage';
import ErrorBoundary from './ErrorBoundary';

export default function App() {
  return (
    <AuthProvider>
      <ErrorBoundary>
        <BrowserRouter>
          <Routes>
            <Route path="/sign-in" element={<SignInPage />} />
            <Route
              path="/"
              element={
                <RequireAuth>
                  <FolderPage />
                </RequireAuth>
              }
            />
            <Route
              path="/folders/:folderId"
              element={
                <RequireAuth>
                  <FolderPage />
                </RequireAuth>
              }
            />
            <Route
              path="/documents/:documentId"
              element={
                <RequireAuth>
                  <DocumentDetailPage />
                </RequireAuth>
              }
            />
            <Route
              path="/search"
              element={
                <RequireAuth>
                  <SearchPage />
                </RequireAuth>
              }
            />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </BrowserRouter>
      </ErrorBoundary>
    </AuthProvider>
  );
}

