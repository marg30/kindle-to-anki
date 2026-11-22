import type { BooksPreviewResponse } from "../types/book";
import type { ProcessResponse } from "../types/report";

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


export async function processBooks(
  uploadId: string,
  bookIds: string[],
  targetLanguage: string
): Promise<ProcessResponse> {
  const response = await fetch(
    `/api/uploads/${uploadId}/process`,
    {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        bookIds,
        targetLanguage,
      }),
    }
  );

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error || "Could not process vocabulary.");
  }

  return response.json();
}