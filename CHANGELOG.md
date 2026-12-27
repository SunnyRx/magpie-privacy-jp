# Changelog

## 0.1.0 · 2026-12-27

- Initial release. Adds 14 independently selectable Japanese personal data categories to Magpie, with Japanese, Chinese and English labels.
- Handles common full-width forms, bracketed labels, invoice/inquiry contexts and unformatted `0120`/`0570` service numbers while returning byte offsets into the original UTF-8 text.
- Adds a local stdin preview (`--preview`), version output (`--version`), a bounded Magpie pipe server (`--rules`), a reproducible multi-platform builder and an isolated Windows integration check.
- Bundles prebuilt cross-platform binaries under `bin/` with `bin/SHA256SUMS` so the plugin works immediately when installed directly from GitHub in Magpie.
- All categories start off. The unlabelled My Number rule is intentionally conservative. Address, name, plate, account and insurance formats have partial coverage.
