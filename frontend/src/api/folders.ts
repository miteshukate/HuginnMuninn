import { apiClient } from './client';

export interface Folder {
  id: string;
  tenantId: string;
  parentId: string | null;
  name: string;
  createdAt: string;
  updatedAt: string;
}

export interface Document {
  id: string;
  tenantId: string;
  folderId: string;
  title: string;
  filename: string;
  contentType: string;
  sizeBytes: number;
  tags: string[];
  etag: string;
  createdAt: string;
  updatedAt: string;
}

export interface DocumentVersion {
  id: string;
  documentId: string;
  versionNumber: number;
  contentType: string;
  sizeBytes: number;
  checksum: string;
  createdAt: string;
  createdBy: string;
}

export interface PaginationMeta {
  page: number;
  pageSize: number;
  total: number;
}

export interface FolderChildrenResponse {
  data: { folders: Folder[]; documents: Document[] };
  meta: PaginationMeta;
}

export async function getRootFolder(): Promise<Folder> {
  const res = await apiClient.get<{ data: Folder }>('/folders/root');
  return res.data.data;
}

export async function getFolder(folderId: string): Promise<Folder> {
  const res = await apiClient.get<{ data: Folder }>(`/folders/${folderId}`);
  return res.data.data;
}

export async function getFolderChildren(
  folderId: string,
  page = 1,
  pageSize = 20
): Promise<FolderChildrenResponse> {
  const res = await apiClient.get<FolderChildrenResponse>(`/folders/${folderId}/children`, {
    params: { page, pageSize },
  });
  return res.data;
}

export async function createFolder(parentId: string, name: string): Promise<Folder> {
  const res = await apiClient.post<{ data: Folder }>('/folders', { parentId, name });
  return res.data.data;
}

export async function renameFolder(folderId: string, name: string): Promise<Folder> {
  const res = await apiClient.patch<{ data: Folder }>(`/folders/${folderId}`, { name });
  return res.data.data;
}

export async function moveFolder(folderId: string, newParentId: string): Promise<Folder> {
  const res = await apiClient.post<{ data: Folder }>(`/folders/${folderId}/move`, { newParentId });
  return res.data.data;
}

export async function deleteFolder(folderId: string): Promise<void> {
  await apiClient.delete(`/folders/${folderId}`);
}

