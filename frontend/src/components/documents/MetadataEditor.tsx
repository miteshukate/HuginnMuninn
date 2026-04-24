import { useState } from 'react';
import type { Document } from '../../api/documents';
import { updateDocument } from '../../api/documents';
import { Button } from '../ui/Button';
import { toast } from '../ui/Toast';
import { parseApiError } from '../../api/client';

interface Props {
  document: Document;
  onSaved: (updated: Document) => void;
}

export function MetadataEditor({ document, onSaved }: Props) {
  const [editing, setEditing] = useState(false);
  const [title, setTitle] = useState(document.title);
  const [tags, setTags] = useState(document.tags.join(', '));
  const [loading, setLoading] = useState(false);
  const [conflictError, setConflictError] = useState(false);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setConflictError(false);
    try {
      const updated = await updateDocument(document.id, {
        title: title.trim(),
        tags: tags ? tags.split(',').map(t => t.trim()).filter(Boolean) : [],
        ifMatch: document.etag,
      });
      toast('Metadata saved', 'success');
      setEditing(false);
      onSaved(updated);
    } catch (err) {
      const ae = parseApiError(err);
      if (ae.code === 'CONFLICT') {
        setConflictError(true);
        toast('Conflict: the document was modified by someone else. Please reload.', 'error');
      } else {
        toast(ae.message, 'error');
      }
    } finally {
      setLoading(false);
    }
  };

  if (!editing) {
    return (
      <div>
        <div className="flex justify-between items-center mb-2">
          <h2 className="font-semibold text-gray-800">{document.title}</h2>
          <Button size="sm" variant="secondary" onClick={() => setEditing(true)}>Edit</Button>
        </div>
        {document.tags.length > 0 && (
          <div className="flex flex-wrap gap-1 mt-1">
            {document.tags.map(tag => (
              <span key={tag} className="px-2 py-0.5 bg-blue-50 text-blue-700 text-xs rounded-full">{tag}</span>
            ))}
          </div>
        )}
      </div>
    );
  }

  return (
    <form onSubmit={handleSave} className="space-y-3">
      {conflictError && (
        <div className="p-2 bg-red-50 border border-red-200 rounded text-sm text-red-700">
          Conflict detected. Please reload to get the latest version.
        </div>
      )}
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
        />
      </div>
      <div className="flex gap-2">
        <Button type="submit" size="sm" loading={loading}>Save</Button>
        <Button type="button" size="sm" variant="ghost" onClick={() => setEditing(false)}>Cancel</Button>
      </div>
    </form>
  );
}

