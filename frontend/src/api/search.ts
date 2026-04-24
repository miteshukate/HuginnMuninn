import { apiClient } from './client';
import type { Document, PaginationMeta } from './folders';

export interface SearchDocumentResult extends Document {
  score: number;
}

export interface SearchParams {
  q?: string;
  folderId?: string;
  tags?: string[];
  page?: number;
  pageSize?: number;
}

export async function searchDocuments(params: SearchParams): Promise<{ data: SearchDocumentResult[]; meta: PaginationMeta }> {
  const res = await apiClient.get<{ data: SearchDocumentResult[]; meta: PaginationMeta }>('/search/documents', {
    params: {
      q: params.q,
      folderId: params.folderId,
      tags: params.tags?.join(','),
      page: params.page ?? 1,
      pageSize: params.pageSize ?? 20,
    },
  });
  return res.data;
}

