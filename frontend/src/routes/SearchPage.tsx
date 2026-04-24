import { useState } from 'react';
import { Link } from 'react-router-dom';
import { searchDocuments, type SearchDocumentResult } from '../api/search';
import { LoadingSkeleton } from '../components/ui/Loading';
import { parseApiError } from '../api/client';

export default function SearchPage() {
  const [query, setQuery] = useState('');
  const [results, setResults] = useState<SearchDocumentResult[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [searched, setSearched] = useState(false);

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');
    try {
      const res = await searchDocuments({ q: query, page: 1, pageSize: 20 });
      setResults(res.data);
      setTotal(res.meta.total);
      setSearched(true);
    } catch (err) {
      setError(parseApiError(err).message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white border-b px-6 py-3 flex items-center gap-4">
        <Link to="/" className="font-bold text-gray-900 text-lg">DMS</Link>
        <span className="text-sm text-gray-500">Search</span>
      </header>

      <main className="max-w-4xl mx-auto px-6 py-6">
        <form onSubmit={handleSearch} className="flex gap-2 mb-6">
          <input
            type="text"
            value={query}
            onChange={e => setQuery(e.target.value)}
            placeholder="Search documents by title, tags…"
            className="flex-1 border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            autoFocus
          />
          <button
            type="submit"
            disabled={loading}
            className="px-4 py-2 bg-blue-600 text-white text-sm rounded hover:bg-blue-700 disabled:opacity-50"
          >
            {loading ? 'Searching…' : 'Search'}
          </button>
        </form>

        {loading && <LoadingSkeleton lines={4} />}
        {error && <div className="text-red-600 text-sm">{error}</div>}

        {searched && !loading && (
          <div>
            <p className="text-sm text-gray-500 mb-3">{total} result{total !== 1 ? 's' : ''} found</p>
            {results.length === 0 ? (
              <p className="text-gray-500">No documents matched your search.</p>
            ) : (
              <ul className="space-y-2">
                {results.map(doc => (
                  <li key={doc.id} className="bg-white border rounded p-4 hover:shadow-sm transition-shadow">
                    <Link to={`/documents/${doc.id}`} className="font-medium text-blue-700 hover:underline">
                      {doc.title}
                    </Link>
                    <p className="text-sm text-gray-500 mt-1">{doc.filename} — {doc.contentType}</p>
                    {doc.tags.length > 0 && (
                      <div className="flex gap-1 mt-2 flex-wrap">
                        {doc.tags.map(t => (
                          <span key={t} className="px-2 py-0.5 bg-gray-100 text-gray-600 rounded-full text-xs">{t}</span>
                        ))}
                      </div>
                    )}
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </main>
    </div>
  );
}

