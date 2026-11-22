import type { BooksPreviewResponse } from "../types/book";

export interface HealthResponse {
  status: string;
}

export async function checkHealth(): Promise<HealthResponse> {
  const response = await fetch("/api/health");

  if (!response.ok) {
    throw new Error("Could not connect to the backend.");
  }

  return response.json();
}

export async function getBooksPreview(
  uploadId: string
): Promise<BooksPreviewResponse> {
  const response = await fetch(
    `/api/uploads/${uploadId}/books`
  );

  if (!response.ok) {
    throw new Error("Could not retrieve books.");
  }

  return response.json();
}