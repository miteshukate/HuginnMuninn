import { useState } from 'react';
import type { Folder } from '../../api/folders';
import { createFolder } from '../../api/folders';
import { Button } from '../ui/Button';
import { toast } from '../ui/Toast';
import { parseApiError } from '../../api/client';

interface Props {
  folder: Folder;
  onRefresh: () => void;
}

export function FolderActions({ folder, onRefresh }: Props) {
  const [creating, setCreating] = useState(false);
  const [newName, setNewName] = useState('');
  const [loading, setLoading] = useState(false);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newName.trim()) return;
    setLoading(true);
    try {
      await createFolder(folder.id, newName.trim());
      toast('Folder created', 'success');
      setCreating(false);
      setNewName('');
      onRefresh();
    } catch (err) {
      toast(parseApiError(err).message, 'error');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex items-center gap-2">
      {creating ? (
        <form onSubmit={handleCreate} className="flex items-center gap-2">
          <input
            autoFocus
            value={newName}
            onChange={e => setNewName(e.target.value)}
            placeholder="Folder name"
            className="border border-gray-300 rounded px-2 py-1 text-sm"
          />
          <Button type="submit" size="sm" loading={loading}>Create</Button>
          <Button type="button" size="sm" variant="ghost" onClick={() => setCreating(false)}>Cancel</Button>
        </form>
      ) : (
        <Button size="sm" variant="secondary" onClick={() => setCreating(true)}>
          + New folder
        </Button>
      )}
    </div>
  );
}

