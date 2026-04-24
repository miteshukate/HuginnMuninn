import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { getDocument, listVersions, type Document, type DocumentVersion } from '../api/documents';
import { MetadataEditor } from '../components/documents/MetadataEditor';
import { DownloadButton } from '../components/documents/DownloadButton';
import { PreviewPanel } from '../components/documents/PreviewPanel';
import { LoadingSkeleton } from '../components/ui/Loading';
import { ToastContainer } from '../components/ui/Toast';
import { parseApiError } from '../api/client';

type Tab = 'overview' | 'preview' | 'versions';

export default function DocumentDetailPage() {
  const { documentId } = useParams<{ documentId: string }>();
  const [doc, setDoc] = useState<Document | null>(null);
  const [versions, setVersions] = useState<DocumentVersion[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [tab, setTab] = useState<Tab>('overview');

  const load = async () => {
    if (!documentId) return;
    setLoading(true);
    setError('');
    try {
      const [d, v] = await Promise.all([
        getDocument(documentId),
        listVersions(documentId),
      ]);
      setDoc(d);
      setVersions(v.data);
    } catch (err) {
      setError(parseApiError(err).message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [documentId]);

  const latestVersion = versions[0];

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white border-b px-6 py-3 flex items-center gap-4">
        <span className="font-bold text-gray-900 text-lg">DMS</span>
        {doc && (
          <Link to={`/folders/${doc.folderId}`} className="text-sm text-gray-500 hover:text-blue-600">
            ← Back to folder
          </Link>
        )}
      </header>

      <main className="max-w-4xl mx-auto px-6 py-6">
        {loading ? (
          <LoadingSkeleton lines={6} />
        ) : error ? (
          <div className="text-red-600">{error}</div>
        ) : doc ? (
          <>
            <div className="bg-white rounded-lg shadow-sm border p-6 mb-6">
              <MetadataEditor document={doc} onSaved={setDoc} />
              <div className="mt-4 grid grid-cols-2 gap-2 text-sm text-gray-600">
                <span>Filename: <strong>{doc.filename}</strong></span>
                <span>Type: <strong>{doc.contentType}</strong></span>
                <span>Size: <strong>{(doc.sizeBytes / 1024).toFixed(1)} KB</strong></span>
                <span>ETag: <code className="text-xs bg-gray-100 px-1">{doc.etag}</code></span>
              </div>
              {latestVersion && (
                <div className="mt-4">
                  <DownloadButton
                    documentId={doc.id}
                    versionId={latestVersion.id}
                    filename={doc.filename}
                  />
                </div>
              )}
            </div>

            {/* Tabs */}
            <div className="border-b mb-4 flex gap-4">
              {(['overview', 'preview', 'versions'] as Tab[]).map(t => (
                <button
                  key={t}
                  onClick={() => setTab(t)}
                  className={`pb-2 text-sm font-medium capitalize border-b-2 transition-colors ${
                    tab === t ? 'border-blue-600 text-blue-700' : 'border-transparent text-gray-500 hover:text-gray-800'
                  }`}
                >
                  {t}
                </button>
              ))}
            </div>

            {tab === 'overview' && (
              <div className="text-sm text-gray-600 space-y-2">
                <p>Created: {new Date(doc.createdAt).toLocaleString()}</p>
                <p>Updated: {new Date(doc.updatedAt).toLocaleString()}</p>
                {doc.tags.length > 0 && (
                  <div className="flex flex-wrap gap-1">
                    {doc.tags.map(t => (
                      <span key={t} className="px-2 py-0.5 bg-blue-50 text-blue-700 rounded-full text-xs">{t}</span>
                    ))}
                  </div>
                )}
              </div>
            )}

            {tab === 'preview' && latestVersion && (
              <PreviewPanel
                documentId={doc.id}
                versionId={latestVersion.id}
                contentType={doc.contentType}
                filename={doc.filename}
              />
            )}

            {tab === 'versions' && (
              <div className="space-y-2">
                {versions.map(v => (
                  <div key={v.id} className="flex items-center justify-between bg-white border rounded p-3">
                    <div className="text-sm">
                      <span className="font-medium">v{v.versionNumber}</span>
                      <span className="text-gray-500 ml-2">{v.contentType}</span>
                      <span className="text-gray-400 ml-2">{(v.sizeBytes / 1024).toFixed(1)} KB</span>
                      <span className="text-gray-400 ml-2">by {v.createdBy}</span>
                    </div>
                    <DownloadButton documentId={doc.id} versionId={v.id} filename={doc.filename} />
                  </div>
                ))}
              </div>
            )}
          </>
        ) : null}
      </main>
      <ToastContainer />
    </div>
  );
}

