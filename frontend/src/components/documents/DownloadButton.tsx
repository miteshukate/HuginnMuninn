import { getDownloadUrl } from '../../api/documents';
import { getToken } from '../../auth/auth';

interface Props {
  documentId: string;
  versionId: string;
  filename: string;
}

export function DownloadButton({ documentId, versionId, filename }: Props) {
  const handleDownload = async () => {
    const url = getDownloadUrl(documentId, versionId);
    const token = getToken();
    const res = await fetch(url, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    });
    if (!res.ok) {
      alert('Download failed');
      return;
    }
    const blob = await res.blob();
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = filename;
    a.click();
    URL.revokeObjectURL(a.href);
  };

  return (
    <button
      onClick={handleDownload}
      className="inline-flex items-center gap-1 px-3 py-1.5 text-sm bg-white border border-gray-300 rounded hover:bg-gray-50 transition-colors"
      aria-label={`Download ${filename}`}
    >
      ↓ Download
    </button>
  );
}

