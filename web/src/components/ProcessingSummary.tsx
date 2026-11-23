import type { ProcessingReport } from "../types/report";

interface Props {
  report: ProcessingReport;
}

export function ProcessingSummary({ report }: Props) {
  const stats = [
    {
      label: "Occurrences",
      value: report.occurrences,
    },
    {
      label: "Successfully processed",
      value: report.successful,
    },
    {
      label: "Dictionary misses",
      value: report.dictionaryMisses,
    },
    {
      label: "Errors",
      value: report.errors,
    },
    {
      label: "Anki notes exported",
      value: report.notes,
    },
  ];

  return (
    <section className="grid grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-5">
      {stats.map((stat) => (
        <div
          key={stat.label}
          className="rounded-xl border border-gray-200 bg-white p-4 shadow-sm"
        >
          <p className="text-sm text-gray-500">{stat.label}</p>
          <p className="mt-2 text-2xl font-semibold text-gray-900">
            {stat.value}
          </p>
        </div>
      ))}
    </section>
  );
}