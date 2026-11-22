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

export interface ProcessResponse {
  message: string;
  jobId: string;
  downloadUrl: string;
  report: ProcessingReport;
}