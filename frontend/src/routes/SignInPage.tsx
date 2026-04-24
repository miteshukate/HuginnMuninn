import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { devSignIn } from '../auth/auth';
import { useAuth } from '../auth/AuthContext';
import { parseApiError } from '../api/client';

export default function SignInPage() {
  const navigate = useNavigate();
  const { setAuthenticated } = useAuth();
  const [tenantId, setTenantId] = useState('');
  const [userId, setUserId] = useState('');
  const [roles, setRoles] = useState('editor');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await devSignIn({ tenantId, userId, roles: roles.split(',').map(r => r.trim()) });
      setAuthenticated(true);
      navigate('/');
    } catch (err) {
      const ae = parseApiError(err);
      setError(ae.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50">
      <div className="bg-white shadow rounded-lg p-8 w-full max-w-md">
        <h1 className="text-2xl font-bold mb-6 text-gray-900">Sign In (Dev Mode)</h1>
        {error && (
          <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded text-red-700 text-sm">{error}</div>
        )}
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Tenant ID (UUID)</label>
            <input
              type="text"
              required
              className="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="e.g. 00000000-0000-0000-0000-000000000001"
              value={tenantId}
              onChange={e => setTenantId(e.target.value)}
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">User ID</label>
            <input
              type="text"
              required
              className="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="e.g. alice"
              value={userId}
              onChange={e => setUserId(e.target.value)}
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Roles (comma-separated)</label>
            <input
              type="text"
              className="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="editor"
              value={roles}
              onChange={e => setRoles(e.target.value)}
            />
          </div>
          <button
            type="submit"
            disabled={loading}
            className="w-full bg-blue-600 text-white py-2 rounded font-medium hover:bg-blue-700 disabled:opacity-50 transition-colors"
          >
            {loading ? 'Signing in…' : 'Sign In'}
          </button>
        </form>
      </div>
    </div>
  );
}

