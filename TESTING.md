# Testing

Run the full automated test suite:

```bash
go test ./...
```

The importer integration test uses the bundled Kindle fixture at
`internal/importer/testdata/vocab.db`; it does not need a separate `KINDLE_DB_PATH`
environment variable or access to a real Kindle device.

Run only that integration test:

```bash
go test ./internal/importer -run TestImportBundledKindleDatabase -v
```

The bundled fixture currently contains 1,630 rows in `WORDS`, 1,897 rows in
`LOOKUPS`, and 14 books in `BOOK_INFO`. The importer returns lookup occurrences,
so its expected result count is 1,897 rather than 1,630.

Tests for the command's definition/translation helpers use fakes and do not call
DWDS or Google Translate. Storage tests use a fresh temporary SQLite database and
apply the real embedded migrations.
