import { useEffect, useState } from "react";
import "./App.css";
import { checkHealth, getBooksPreview } from "./services/api";
import { BookSelection } from "./components/BookSelection";
import type { BookPreview } from "./types/book";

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
    // We'll connect this to the processing endpoint in the next step.
    console.log("Selected book IDs:", selectedBookIds);
    const response = await fetch(`/api/uploads/${upload?.uploadId}/process`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        bookIds: selectedBookIds,
        targetLanguage: "en",
      }),
    });

    if (!response.ok) {
      throw new Error(await response.text() || "Cards creation failed.");
    }

    
  }

  const stats = [
    { label: "Occurrences", value: "—" },
    { label: "Processed", value: "—" },
    { label: "Cache hits", value: "—" },
    { label: "Errors", value: "—" },
  ];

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
            />
          )}
        </section>
      )}

      <section className="panel">
        <h2>Processing overview</h2>
        <div className="stats-grid">
          {stats.map((stat) => (
            <article className="stat-card" key={stat.label}>
              <span className="muted">{stat.label}</span>
              <strong>{stat.value}</strong>
            </article>
          ))}
        </div>
        <p className="muted">
          Statistics will appear here when a processing job starts.
        </p>
      </section>

      <section className="panel">
        <h2>Recent activity</h2>
        <p className="muted">No processing jobs yet.</p>
      </section>
    </main>
  );
}

export default App;