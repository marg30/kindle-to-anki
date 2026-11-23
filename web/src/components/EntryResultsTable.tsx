import type { EntryResult } from "../types/report";

interface Props {
  results: EntryResult[];
}

function formatDictionaryMethod(method: string) {
  const labels: Record<string, string> = {
    kindle_lemma: "Kindle lemma",
    original_word: "Original word",
    morphology: "Morphology",
    none: "Not found",
  };

  return labels[method] ?? method ?? "—";
}

export function EntryResultsTable({ results }: Props) {
  if (results.length === 0) {
    return (
      <p className="py-8 text-center text-sm text-gray-500">
        No vocabulary entries to display.
      </p>
    );
  }

  return (
    <div className="overflow-x-auto rounded-xl border border-gray-200 bg-white shadow-sm">
      <table className="w-full text-left text-sm">
        <thead className="bg-gray-50 text-xs uppercase text-gray-500">
          <tr>
            <th className="px-4 py-3">Word</th>
            <th className="px-4 py-3">Kindle lemma</th>
            <th className="px-4 py-3">Resolved lemma</th>
            <th className="px-4 py-3">Dictionary</th>
            <th className="px-4 py-3">Lookup method</th>
            <th className="px-4 py-3">Translation</th>
            <th className="px-4 py-3">Status</th>
          </tr>
        </thead>

        <tbody className="divide-y divide-gray-100">
          {results.map((entry, index) => (
            <tr
              key={`${entry.originalWord}-${entry.bookTitle}-${index}`}
              className="hover:bg-gray-50"
            >
              <td className="px-4 py-3 font-medium text-gray-900">
                {entry.originalWord}
                <p className="mt-1 text-xs font-normal text-gray-400">
                  {entry.bookTitle}
                </p>
              </td>

              <td className="px-4 py-3 text-gray-600">
                {entry.kindleLemma || "—"}
              </td>

              <td className="px-4 py-3 text-gray-600">
                {entry.resolvedLemma || "—"}
              </td>

              <td className="px-4 py-3">
                {entry.dictionaryFound ? (
                  <span className="text-green-700">Found</span>
                ) : (
                  <span className="text-amber-700">Not found</span>
                )}
              </td>

              <td className="px-4 py-3 text-gray-600">
                {formatDictionaryMethod(entry.dictionaryMethod)}
              </td>

              <td className="px-4 py-3 text-gray-600">
                <span title="Translation cache hits">
                  {entry.translationCacheHits} cached
                </span>
                <span className="mx-1 text-gray-300">·</span>
                <span title="Translation API requests">
                  {entry.translationAPIRequests} API
                </span>
              </td>

              <td className="px-4 py-3">
                {entry.successful ? (
                  <span className="rounded-full bg-green-50 px-2.5 py-1 text-xs font-medium text-green-700">
                    Success
                  </span>
                ) : (
                  <span
                    className="rounded-full bg-red-50 px-2.5 py-1 text-xs font-medium text-red-700"
                    title={entry.error}
                  >
                    Error
                  </span>
                )}
                {entry.error && (
                  <p className="mt-1 max-w-xs text-xs text-red-600">
                    {entry.error}
                  </p>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}