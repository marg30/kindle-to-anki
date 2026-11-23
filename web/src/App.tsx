import { useEffect, useState } from "react";
import "./App.css";
import { checkHealth, getBooksPreview, processBooks } from "./services/api";
import { BookSelection } from "./components/BookSelection";
import { ProcessingSummary } from "./components/ProcessingSummary";
import { EntryResultsTable } from "./components/EntryResultsTable";
import type { BookPreview } from "./types/book";
import type { ProcessingReport, ProcessResponse } from "./types/report";

type UploadResponse = {
  uploadId: string;
  filename: string;
  occurrences: number;
};

function App() {
  const [file, setFile] = useState<File | null>(null);
  const [uploading, setUploading] = useState(false);
  const [previewLoading, setPreviewLoading] = useState(false);
  
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [previewError, setPreviewError] = useState("");
  
  const [upload, setUpload] = useState<UploadResponse | null>(null);
  const [books, setBooks] = useState<BookPreview[]>([]);
  const [backendStatus, setBackendStatus] = useState("Checking...");
  const [report, setReport] = useState<ProcessingReport | null>(null);
  const [processingResult, setProcessingResult] = useState<ProcessResponse | null>(null);
  const [processing, setProcessing] = useState(false);
  const [downloadUrl, setDownloadUrl] = useState<string | null>(null);   

  useEffect(() => {
    checkHealth()
      .then(() => setBackendStatus("Connected"))
      .catch(() => setBackendStatus("Disconnected"));
  }, []);

  function handleFileChange(event: React.ChangeEvent<HTMLInputElement>) {
    const selectedFile = event.target.files?.[0] ?? null;

    setError("");
    setMessage("");
    setPreviewError("");
    setUpload(null);
    setBooks([]);
    setReport(null);
    setDownloadUrl(null);

    if (!selectedFile) {
      setFile(null);
      return;
    }

    const validExtension = /\.(db|sqlite|sqlite3)$/i.test(
      selectedFile.name
    );

    if (!validExtension) {
      setFile(null);
      setError(
        "Please select a SQLite database (.db, .sqlite or .sqlite3)."
      );
      return;
    }

    setFile(selectedFile);
  }

  async function handleUpload(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (!file) return;

    setUploading(true);
    setError("");
    setMessage("");
    setPreviewError("");
    setUpload(null);
    setBooks([]);
    setReport(null);
    setDownloadUrl(null);

    try {
      const formData = new FormData();
      formData.append("file", file);

      const response = await fetch("/api/uploads", {
        method: "POST",
        body: formData,
      });

      if (!response.ok) {
        throw new Error(await response.text() || "Upload failed.");
      }

      const result: UploadResponse = await response.json();

      setUpload(result);
      setMessage("Database uploaded successfully.");
      setFile(null);

      // Retrieve the books after the upload succeeds.
      setPreviewLoading(true);

      try {
        const preview = await getBooksPreview(result.uploadId);
        setBooks(preview.books);
      } catch (err) {
        setPreviewError(
          err instanceof Error
            ? err.message
            : "Could not retrieve books."
        );
      } finally {
        setPreviewLoading(false);
      }
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Something went wrong."
      );
    } finally {
      setUploading(false);
    }
  }

  async function handleContinue(selectedBookIds: string[]) {
    if (!upload) return;

    setProcessing(true);
    setError("");
    setReport(null);
    setDownloadUrl(null);

    try {
      const result = await processBooks(
        upload.uploadId,
        selectedBookIds,
        "en"
      );

      setReport(result.report);
      setDownloadUrl(result.downloadUrl);
      setMessage("Vocabulary processed successfully.");
      setProcessingResult(result);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not process vocabulary."
      );
    } finally {
      setProcessing(false);
    }
  }

  const stats = report
    ? [
        { label: "Occurrences", value: report.occurrences },
        { label: "Successful", value: report.successful },
        {
          label: "Dictionary misses",
          value: report.dictionaryMisses,
        },
        { label: "Errors", value: report.errors },
        {
          label: "Definition cache hits",
          value: report.definitionCacheHits,
        },
        {
          label: "Definition API requests",
          value: report.definitionAPIRequests,
        },
        {
          label: "Translation cache hits",
          value: report.translationCacheHits,
        },
        {
          label: "Translation API requests",
          value: report.translationAPIRequests,
        },
        { label: "Anki notes exported", value: report.notes },
      ]
    : [];

  return (
    <main className="container">
      <header className="header">
        <div>
          <h1>Kindle to Anki</h1>
          <p>Import, process and export your Kindle vocabulary.</p>
          <p>Backend: {backendStatus}</p>
        </div>
        <span className="status-badge">Local app</span>
      </header>

      <section className="panel">
        <h2>Import vocabulary</h2>
        <p className="muted">
          Upload the vocab.db file from your Kindle.
        </p>

        <form onSubmit={handleUpload}>
          <label className="upload-area" htmlFor="database-file">
            <span className="upload-icon">↑</span>
            <strong>
              {file ? file.name : "Choose your Kindle database"}
            </strong>
            <span className="muted">
              {file
                ? `${(file.size / 1024 / 1024).toFixed(2)} MB`
                : "SQLite files: .db, .sqlite, .sqlite3"}
            </span>
            <input
              id="database-file"
              type="file"
              accept=".db,.sqlite,.sqlite3"
              onChange={handleFileChange}
            />
          </label>

          <div className="form-actions">
            <button type="submit" disabled={!file || uploading}>
              {uploading ? "Uploading..." : "Upload database"}
            </button>
          </div>
        </form>

        {message && <p className="success-message">{message}</p>}
        {error && <p className="error-message">{error}</p>}

        {upload && (
          <p className="muted">
            Uploaded {upload.filename}. Found {upload.occurrences} vocabulary
            occurrences.
          </p>
        )}
      </section>

      {upload && (
        <section className="panel">
          <h2>Select books</h2>

          {previewLoading && (
            <p className="muted">Loading books...</p>
          )}

          {previewError && (
            <p className="error-message">{previewError}</p>
          )}

          {!previewLoading && !previewError && (
            <BookSelection
              key={upload.uploadId}
              books={books}
              onContinue={handleContinue}
              processing={processing}
            />
          )}
        </section>
      )}

      <section className="panel">
        <h2>Processing overview</h2>

        {!report && !processing && (
          <p className="muted">
            Processing statistics will appear here after you process your
            vocabulary.
          </p>
        )}

        {processing && (
          <p className="muted">Processing your vocabulary. Please wait...</p>
        )}

        {report && (
          <>
            <div className="stats-grid">
              {stats.map((stat) => (
                <article className="stat-card" key={stat.label}>
                  <span className="muted">{stat.label}</span>
                  <strong>{stat.value}</strong>
                </article>
              ))}
            </div>

            {downloadUrl && (
              <div className="form-actions">
                <a
                  className="download-button"
                  href={downloadUrl}
                  download
                >
                  ↓ Download Anki file
                </a>
              </div>
            )}
          </>
        )}
      </section>

      {processingResult && (
      <section className="mt-8 space-y-6">
        <div>
          <h2 className="text-2xl font-semibold text-gray-900">
            Processing complete
          </h2>
          <p className="mt-1 text-sm text-gray-500">
            Your Kindle vocabulary has been processed.
          </p>
        </div>

        <ProcessingSummary report={processingResult.report} />

        <div>
          <h3 className="mb-3 text-lg font-semibold text-gray-900">
            API usage
          </h3>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="rounded-xl border bg-white p-4">
              <p className="font-medium">Dictionary</p>
              <p className="mt-2 text-sm text-gray-600">
                {processingResult.report.definitionCacheHits} cache hits
              </p>
              <p className="text-sm text-gray-600">
                {processingResult.report.definitionAPIRequests} API requests
              </p>
            </div>

            <div className="rounded-xl border bg-white p-4">
              <p className="font-medium">Translations</p>
              <p className="mt-2 text-sm text-gray-600">
                {processingResult.report.translationCacheHits} cache hits
              </p>
              <p className="text-sm text-gray-600">
                {processingResult.report.translationAPIRequests} API requests
              </p>
            </div>
          </div>
        </div>

        <div>
          <h3 className="mb-3 text-lg font-semibold text-gray-900">
            Vocabulary details
          </h3>

          <EntryResultsTable results={processingResult.results} />
        </div>

        <a
          href={`${processingResult.downloadUrl}`}
          className="inline-flex items-center rounded-lg bg-green-700 px-5 py-3
                    font-medium text-white shadow-sm transition hover:bg-green-800"
        >
          Download Anki file
        </a>
      </section>
    )}

      <section className="panel">
        <h2>Recent activity</h2>
        <p className="muted">No processing jobs yet.</p>
      </section>
    </main>
  );
}

export default App;