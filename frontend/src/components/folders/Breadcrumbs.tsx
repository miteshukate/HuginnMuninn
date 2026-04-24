import { Link } from 'react-router-dom';
import type { Folder } from '../../api/folders';

interface Props {
  breadcrumbs: Folder[];
}

export function Breadcrumbs({ breadcrumbs }: Props) {
  return (
    <nav aria-label="Breadcrumb" className="text-sm text-gray-500 flex flex-wrap items-center gap-1">
      {breadcrumbs.map((folder, idx) => (
        <span key={folder.id} className="flex items-center gap-1">
          {idx > 0 && <span>/</span>}
          {idx < breadcrumbs.length - 1 ? (
            <Link to={`/folders/${folder.id}`} className="hover:text-blue-600 transition-colors">
              {folder.name === '/' ? 'Root' : folder.name}
            </Link>
          ) : (
            <span className="text-gray-800 font-medium">
              {folder.name === '/' ? 'Root' : folder.name}
            </span>
          )}
        </span>
      ))}
    </nav>
  );
}

