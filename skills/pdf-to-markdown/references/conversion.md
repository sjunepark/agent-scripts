# Conversion fallback and diagnostics

## If Python is unavailable

When Xberg is installed, inspect the bundled `scripts/convert_pdf.py` before
using another runner. Match the wrapper's command construction, validation
and file handling. Report the missing capability if any guarantee is absent.

- Invoke the executable with an argument list and no shell. On Windows use
  the native `xberg.exe` behind npm's `xberg.cmd`. A command interpreter can
  misread `<`, `&` or `%` in options and filenames.
- Request JSON for validation. Preserve the whole-document Markdown body.
  Do not retain parser JSON. Reject missing, empty or inconsistent output.
- With page markers enabled, supply a randomized private marker through
  `--config-json`. Public page comments can be part of the source. Require
  contiguous 1-based page records matching the declared physical count even
  if markers are disabled. Restore a missing marker only when the metadata
  identifies a blank page. Reject irreconcilable counts or marker order.
- Convert only private markers to `<!-- PAGE n -->` on separate lines with
  surrounding blank lines. Report physical, nonblank and blank counts and
  the number of restored markers.
- Keep the PDF unchanged. Write to a temporary file and publish atomically
  only after validation. Protect existing output even if another process
  creates it during conversion. Never overwrite without explicit permission
  for that file.

## Extraction warnings

Repeated `pdf_oxide` dictionary-as-stream warnings indicate that unusual
or malformed PDF objects were treated as empty streams. Inspect affected
visual content. Check structured processing warnings against the pages or
pipeline steps they identify. Keep the summary bounded.

## Layout failures

The wrapper's `--layout` adds `--layout --layout-strategy auto
--use-layout-for-markdown` to Xberg. An ONNX Runtime API mismatch can cause
a later `Mutex poisoned` error. Check the first diagnostic. On Windows an
older `C:\Windows\System32\onnxruntime.dll` may have loaded. Point
`ORT_DYLIB_PATH` at a compatible runtime only with authorization. Do not
replace system libraries or publish partial layout output.
