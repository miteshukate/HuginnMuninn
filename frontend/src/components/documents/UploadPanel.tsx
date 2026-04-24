import { useState } from 'react';
import { uploadDocument } from '../../api/documents';
import { Button } from '../ui/Button';
import { toast } from '../ui/Toast';
import { parseApiError } from '../../api/client';

interface Props {
  folderId: string;
  onUploadComplete: () => void;
}

export function UploadPanel({ folderId, onUploadComplete }: Props) {
  const [open, setOpen] = useState(false);
  const [file, setFile] = useState<File | null>(null);
  const [title, setTitle] = useState('');
  const [tags, setTags] = useState('');
  const [progress, setProgress] = useState(0);
  const [uploading, setUploading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!file || !title.trim()) return;
    setUploading(true);
    setProgress(0);
    try {
      await uploadDocument({
        folderId,
        title: title.trim(),
        file,
        tags: tags ? tags.split(',').map(t => t.trim()).filter(Boolean) : [],
        onProgress: setProgress,
      });
      toast('Document uploaded', 'success');
      setOpen(false);
      setFile(null);
      setTitle('');
      setTags('');
      onUploadComplete();
    } catch (err) {
      toast(parseApiError(err).message, 'error');
    } finally {
      setUploading(false);
    }
  };

  if (!open) {
    return (
      <Button size="sm" onClick={() => setOpen(true)}>
        ↑ Upload document
      </Button>
    );
  }

  return (
    <div className="border border-gray-200 rounded-lg p-4 bg-white shadow-sm">
      <h3 className="font-medium mb-3 text-gray-900">Upload Document</h3>
      <form onSubmit={handleSubmit} className="space-y-3">
        <div>
          <label className="block text-xs text-gray-600 mb-1">File *</label>
          <input
            type="file"
            required
            className="block text-sm"
            onChange={e => {
              const f = e.target.files?.[0] ?? null;
              setFile(f);
              if (f && !title) setTitle(f.name.replace(/\.[^/.]+$/, ''));
            }}
          />
        </div>
        <div>
          <label className="block text-xs text-gray-600 mb-1">Title *</label>
          <input
            type="text"
            required
            value={title}
            onChange={e => setTitle(e.target.value)}
            className="w-full border border-gray-300 rounded px-2 py-1 text-sm"
          />
        </div>
        <div>
          <label className="block text-xs text-gray-600 mb-1">Tags (comma-separated)</label>
          <input
            type="text"
            value={tags}
            onChange={e => setTags(e.target.value)}
            className="w-full border border-gray-300 rounded px-2 py-1 text-sm"
            placeholder="tag1, tag2"
          />
        </div>
        {uploading && (
          <div className="h-2 bg-gray-200 rounded overflow-hidden">
            <div
              className="h-full bg-blue-500 transition-all"
              style={{ width: `${progress}%` }}
            />
          </div>
        )}
        <div className="flex gap-2">
          <Button type="submit" size="sm" loading={uploading}>Upload</Button>
          <Button type="button" size="sm" variant="ghost" onClick={() => setOpen(false)}>Cancel</Button>
        </div>
      </form>
    </div>
  );
}

