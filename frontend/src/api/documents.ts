import { apiClient } from './client';
import type { Document, DocumentVersion, PaginationMeta } from './folders';

export type { Document, DocumentVersion };

export async function getDocument(documentId: string): Promise<Document> {
  const res = await apiClient.get<{ data: Document }>(`/documents/${documentId}`);
  return res.data.data;
}

export async function listVersions(
  documentId: string,
  page = 1,
  pageSize = 20
): Promise<{ data: DocumentVersion[]; meta: PaginationMeta }> {
  const res = await apiClient.get<{ data: DocumentVersion[]; meta: PaginationMeta }>(
    `/documents/${documentId}/versions`,
    { params: { page, pageSize } }
  );
  return res.data;
}

export interface UploadDocumentParams {
  folderId: string;
  title: string;
  file: File;
  tags?: string[];
  onProgress?: (pct: number) => void;
}

export async function uploadDocument(params: UploadDocumentParams): Promise<Document> {
  const form = new FormData();
  form.append('folderId', params.folderId);
  form.append('title', params.title);
  form.append('file', params.file);
  if (params.tags) {
    params.tags.forEach(t => form.append('tags[]', t));
  }
  const res = await apiClient.post<{ data: Document }>('/documents', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (ev) => {
      if (ev.total && params.onProgress) {
        params.onProgress(Math.round((ev.loaded / ev.total) * 100));
      }
    },
  });
  return res.data.data;
}

export async function addVersion(documentId: string, file: File, onProgress?: (pct: number) => void): Promise<DocumentVersion> {
  const form = new FormData();
  form.append('file', file);
  const res = await apiClient.post<{ data: DocumentVersion }>(`/documents/${documentId}/versions`, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (ev) => {
      if (ev.total && onProgress) {
        onProgress(Math.round((ev.loaded / ev.total) * 100));
      }
    },
  });
  return res.data.data;
}

export interface UpdateDocumentParams {
  title?: string;
  tags?: string[];
  properties?: Record<string, string>;
  ifMatch?: string;
}

export async function updateDocument(documentId: string, params: UpdateDocumentParams): Promise<Document> {
  const headers: Record<string, string> = {};
  if (params.ifMatch) {
    headers['If-Match'] = `"${params.ifMatch}"`;
  }
  const res = await apiClient.patch<{ data: Document }>(
    `/documents/${documentId}`,
    { title: params.title, tags: params.tags, properties: params.properties },
    { headers }
  );
  return res.data.data;
}

export function getDownloadUrl(documentId: string, versionId: string): string {
  return `${apiClient.defaults.baseURL}/documents/${documentId}/versions/${versionId}/download`;
}

export function getPreviewUrl(documentId: string, versionId: string): string {
  return `${apiClient.defaults.baseURL}/documents/${documentId}/versions/${versionId}/preview`;
}

