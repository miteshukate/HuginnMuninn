import { Link } from 'react-router-dom';
import type { Folder } from '../../api/folders';

interface Props {
  folders: Folder[];
}

export function FolderTree({ folders }: Props) {
  if (folders.length === 0) return null;
  return (
    <ul className="space-y-1">
      {folders.map(folder => (
        <li key={folder.id}>
          <Link
            to={`/folders/${folder.id}`}
            className="flex items-center gap-2 px-3 py-2 rounded text-sm text-gray-700 hover:bg-gray-100 transition-colors"
          >
            <span>📁</span>
            <span>{folder.name}</span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

