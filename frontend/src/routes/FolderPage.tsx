import { useEffect, useState, useCallback } from 'react';
import { useParams, useNavigate, Link as RouterLink } from 'react-router-dom';
import { getRootFolder, getFolder, getFolderChildren, type Folder, type Document } from '../api/folders';
import { Breadcrumbs } from '../components/folders/Breadcrumbs';
import { FolderTree } from '../components/folders/FolderTree';
import { FolderActions } from '../components/folders/FolderActions';
import { DocumentTable } from '../components/documents/DocumentTable';
import { UploadPanel } from '../components/documents/UploadPanel';
import { ToastContainer } from '../components/ui/Toast';
import { LoadingSkeleton } from '../components/ui/Loading';
import { parseApiError } from '../api/client';
import { signOut } from '../auth/auth';
import { useAuth } from '../auth/AuthContext';

export default function FolderPage() {
  const { folderId } = useParams<{ folderId?: string }>();
  const navigate = useNavigate();
  const { setAuthenticated } = useAuth();

  const [folder, setFolder] = useState<Folder | null>(null);
  const [childFolders, setChildFolders] = useState<Folder[]>([]);
  const [documents, setDocuments] = useState<Document[]>([]);
  const [breadcrumbs, setBreadcrumbs] = useState<Folder[]>([]);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const pageSize = 20;

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      let currentFolder: Folder;
      if (!folderId) {
        currentFolder = await getRootFolder();
        navigate(`/folders/${currentFolder.id}`, { replace: true });
        return;
      } else {
        currentFolder = await getFolder(folderId);
      }
      setFolder(currentFolder);

      const children = await getFolderChildren(folderId!, page, pageSize);
      setChildFolders(children.data.folders);
      setDocuments(children.data.documents);
      setTotal(children.meta.total);

      // Build breadcrumb trail
      const trail: Folder[] = [currentFolder];
      let cur = currentFolder;
      while (cur.parentId) {
        const parent = await getFolder(cur.parentId);
        trail.unshift(parent);
        cur = parent;
      }
      setBreadcrumbs(trail);
    } catch (err) {
      setError(parseApiError(err).message);
    } finally {
      setLoading(false);
    }
  }, [folderId, page]);

  useEffect(() => { load(); }, [load]);

  const handleSignOut = async () => {
    await signOut();
    setAuthenticated(false);
    navigate('/sign-in');
  };

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white border-b px-6 py-3 flex justify-between items-center">
        <div className="flex items-center gap-4">
          <span className="font-bold text-gray-900 text-lg">DMS</span>
          <RouterLink to="/search" className="text-sm text-gray-600 hover:text-blue-600">Search</RouterLink>
        </div>
        <button onClick={handleSignOut} className="text-sm text-gray-500 hover:text-gray-800">Sign out</button>
      </header>

      <main className="max-w-6xl mx-auto px-6 py-6">
        {loading ? (
          <LoadingSkeleton lines={5} />
        ) : error ? (
          <div className="text-red-600">{error}</div>
        ) : folder ? (
          <>
            <Breadcrumbs breadcrumbs={breadcrumbs} />
            <div className="mt-4 flex justify-between items-center mb-4">
              <h1 className="text-xl font-semibold text-gray-900">
                {folder.name === '/' ? 'Root' : folder.name}
              </h1>
              <FolderActions folder={folder} onRefresh={load} />
            </div>

            {childFolders.length > 0 && (
              <section className="mb-6">
                <h2 className="text-sm font-medium text-gray-500 mb-2">Folders</h2>
                <FolderTree folders={childFolders} />
              </section>
            )}

            <section>
              <div className="flex justify-between items-center mb-3">
                <h2 className="text-sm font-medium text-gray-500">Documents</h2>
                <UploadPanel folderId={folder.id} onUploadComplete={load} />
              </div>
              <DocumentTable documents={documents} />
              {total > pageSize && (
                <div className="mt-4 flex gap-2 justify-center">
                  <button
                    disabled={page === 1}
                    onClick={() => setPage(p => p - 1)}
                    className="px-3 py-1 text-sm border rounded disabled:opacity-50"
                  >
                    Previous
                  </button>
                  <span className="px-3 py-1 text-sm text-gray-600">
                    Page {page} / {Math.ceil(total / pageSize)}
                  </span>
                  <button
                    disabled={page >= Math.ceil(total / pageSize)}
                    onClick={() => setPage(p => p + 1)}
                    className="px-3 py-1 text-sm border rounded disabled:opacity-50"
                  >
                    Next
                  </button>
                </div>
              )}
            </section>
          </>
        ) : null}
      </main>
      <ToastContainer />
    </div>
  );
}

