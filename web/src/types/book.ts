export interface BookPreview {
  id: string;
  title: string;
  authors: string;
  language: string;
  vocabularyCount: number;
  occurrenceCount: number;
}

export interface BooksPreviewResponse {
  uploadId: string;
  totalBooks: number;
  books: BookPreview[];
}