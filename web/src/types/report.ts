export interface ProcessingReport {
  occurrences: number;
  successful: number;
  dictionaryMisses: number;
  errors: number;
  definitionCacheHits: number;
  definitionAPIRequests: number;
  translationCacheHits: number;
  translationAPIRequests: number;
  notes: number;
}

export interface EntryResult {
  originalWord: string;
  kindleLemma: string;
  resolvedLemma: string;
  bookTitle: string;
  dictionaryFound: boolean;
  dictionaryMethod: string;
  translationCacheHits: number;
  translationAPIRequests: number;
  successful: boolean;
  error?: string;
}

export interface ProcessResponse {
  message: string;
  jobId: string;
  report: ProcessingReport;
  results: EntryResult[];
  downloadUrl: string;
}