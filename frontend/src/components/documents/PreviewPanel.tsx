import { getPreviewUrl } from '../../api/documents';

const PREVIEWABLE = ['application/pdf', 'image/jpeg', 'image/png', 'image/gif', 'image/webp', 'image/svg+xml', 'text/plain'];

interface Props {
  documentId: string;
  versionId: string;
  contentType: string;
  filename: string;
}

export function PreviewPanel({ documentId, versionId, contentType, filename }: Props) {
  const canPreview = PREVIEWABLE.includes(contentType);
  const url = getPreviewUrl(documentId, versionId);

  if (!canPreview) {
    return (
      <div className="text-center py-12 text-gray-500">
        <p className="text-lg mb-2">Preview not available</p>
        <p className="text-sm">This file type ({contentType}) cannot be previewed in the browser.</p>
      </div>
    );
  }

  if (contentType.startsWith('image/')) {
    return (
      <div className="flex justify-center p-4">
        <img
          src={url}
          alt={filename}
          className="max-w-full max-h-[70vh] rounded shadow"
          // Auth header cannot be set on img src; use token in URL for preview (dev only approach)
        />
      </div>
    );
  }

  // PDF and text
  return (
    <iframe
      src={url}
      title={`Preview: ${filename}`}
      className="w-full h-[70vh] border rounded"
    />
  );
}

