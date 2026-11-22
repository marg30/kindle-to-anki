import { useState } from "react";
import type { BookPreview } from "../types/book";

interface BookSelectionProps {
  books: BookPreview[];
  onContinue: (selectedBookIds: string[]) => void;
  processing: boolean
}

export function BookSelection({
  books,
  onContinue,
  processing
}: BookSelectionProps) {
  const [selectedIds, setSelectedIds] = useState<string[]>([]);

  const allSelected =
    books.length > 0 &&
    books.every((book) => selectedIds.includes(book.id));

  const selectedOccurrences = books
    .filter((book) => selectedIds.includes(book.id))
    .reduce((total, book) => total + book.occurrenceCount, 0);

  function toggleBook(bookId: string) {
    setSelectedIds((current) =>
      current.includes(bookId)
        ? current.filter((id) => id !== bookId)
        : [...current, bookId]
    );
  }

  function toggleAll() {
    setSelectedIds(
      allSelected ? [] : books.map((book) => book.id)
    );
  }

  if (books.length === 0) {
    return <p className="muted">No books with vocabulary were found.</p>;
  }

  return (
    <div className="book-selection">
      <div className="selection-header">
        <p className="muted">
          Select the books whose vocabulary you want to export.
        </p>

        <button type="button" className="secondary-button" onClick={toggleAll}>
          {allSelected ? "Deselect all" : "Select all"}
        </button>
      </div>

      <div className="book-list">
        {books.map((book) => (
          <label className="book-item" key={book.id}>
            <input
              type="checkbox"
              checked={selectedIds.includes(book.id)}
              onChange={() => toggleBook(book.id)}
            />

            <div className="book-details">
              <strong>{book.title}</strong>
              <span className="muted">{book.authors}</span>
              <span className="muted">
                {book.language.toUpperCase()} ·{" "}
                {book.vocabularyCount} unique words ·{" "}
                {book.occurrenceCount} occurrences
              </span>
            </div>
          </label>
        ))}
      </div>

      <div className="selection-footer">
        <p className="muted">
          {selectedIds.length} of {books.length} books selected
          {" · "}
          {selectedOccurrences} occurrences
        </p>

        <button
          type="button"
          disabled={selectedIds.length === 0 || processing}
          onClick={() => onContinue(selectedIds)}
        >
          {processing ? "Processing..." : "Continue"}
        </button>
      </div>
    </div>
  );
}