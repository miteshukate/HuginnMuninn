import type { Document } from '../../api/folders';
import { Link } from 'react-router-dom';

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' });
}

interface Props {
  documents: Document[];
}

export function DocumentTable({ documents }: Props) {
  if (documents.length === 0) {
    return <p className="text-sm text-gray-500">No documents in this folder.</p>;
  }
  return (
    <table className="w-full text-sm border-collapse">
      <thead>
        <tr className="border-b text-left text-gray-500">
          <th className="pb-2 pr-4 font-medium">Title</th>
          <th className="pb-2 pr-4 font-medium">Filename</th>
          <th className="pb-2 pr-4 font-medium">Type</th>
          <th className="pb-2 pr-4 font-medium">Size</th>
          <th className="pb-2 pr-4 font-medium">Uploaded</th>
          <th className="pb-2 font-medium">Updated</th>
        </tr>
      </thead>
      <tbody>
        {documents.map(doc => (
          <tr key={doc.id} className="border-b hover:bg-gray-50 transition-colors">
            <td className="py-2 pr-4">
              <Link to={`/documents/${doc.id}`} className="text-blue-600 hover:underline font-medium">
                {doc.title}
              </Link>
            </td>
            <td className="py-2 pr-4 text-gray-600">{doc.filename}</td>
            <td className="py-2 pr-4 text-gray-500">{doc.contentType}</td>
            <td className="py-2 pr-4 text-gray-500">{formatBytes(doc.sizeBytes)}</td>
            <td className="py-2 pr-4 text-gray-500">{formatDate(doc.createdAt)}</td>
            <td className="py-2 text-gray-500">{formatDate(doc.updatedAt)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

