---
name: pdf-to-markdown
description: "Convert PDFs into validated whole-document Markdown using Xberg, including Korean scan OCR and layout recovery. Use for saved agent-readable text artifacts; excludes summary-only questions, PDF editing, and targeted structured extraction."
---

# PDF to Markdown

Create a validated Markdown copy while preserving the PDF as the visual
authority. Where permitted, save `report.md` next to `report.pdf`. Retain
parser JSON, coordinates, extracted assets or chunks only when the user
names a consumer for them.

## Convert safely

1. Resolve each source PDF and intended output path. For a read-only source
   library, use `--output` in the authorized working folder. Keep confidential
   material inside the engagement. If the destination is unclear, resolve
   it before conversion. Process PDFs one at a time for independent checks.
2. If the intended output exists, use `--overwrite` only when the user has
   explicitly authorized replacing that exact file. If that authority is
   missing, stop before conversion. Do not invent an alternate destination;
   use another path only when the user selects or approves it.
3. Check for the `xberg` executable. If it is missing, identify the current
   official installation method for the host platform and use applicable user
   approval, requesting it only when absent. Do not run an install script,
   package manager, or model download prewarming beyond that approval.
4. Run the [wrapper](scripts/convert_pdf.py) from the loaded skill, using absolute input
   and output paths. This example assumes a writable source folder.

   ```bash
   python3 "<skill-dir>/scripts/convert_pdf.py" /absolute/path/report.pdf
   ```

   Keep the wrapper's whole-document Markdown and atomic publication.
   Never join per-page text or redirect parser output into the destination.
   If Python is unavailable, read the [fallback and diagnostics](references/conversion.md)
   before choosing a runner. Stop if it cannot protect the original and
   destination or validate every physical page.
5. For a PDF that contains scanned Korean pages, add `--korean-ocr`. This uses
   PaddleOCR with explicit Korean selection and OCRs only pages classified as
   scans while retaining native text elsewhere:

   ```bash
   python3 "<skill-dir>/scripts/convert_pdf.py" /absolute/path/report.pdf --korean-ocr
   ```

   The first PaddleOCR use may download models as part of the requested
   conversion. Tell the user before starting when network use or model storage
   is material in the current environment.

Do not OCR a born-digital PDF merely because its language is Korean. Use
`--force-ocr` only when the entire document is image-only or its text layer is
demonstrably broken; combine it with `--korean-ocr` for Korean documents.

## Validate and escalate

After every conversion:

1. Inspect the beginning, middle, and end of the Markdown. Check headings,
   paragraph order, tables, lists, code, Hangul where expected, numbers, dates,
   missing pages, suspicious repetition, mojibake, and abrupt density changes.
2. Read the wrapper's validation summary. It reports physical, nonblank, and
   blank page counts and, when nonzero, how many blank-page markers it restored.
   Compare that total with an independent PDF page count when a PDF inspection
   capability is available. A blank page can legitimately contain no text, but
   it must still have a marker in the final Markdown unless `--no-page-markers`
   was requested.
   Check pages affected by parser warnings against the rendered PDF. See
   the diagnostic reference above for malformed objects and layout failures.
3. If ordinary extraction loses reading order, headings, tables, lists, or
   figure placement, rerun to a temporary comparison file with `--layout`:

   ```bash
   python3 "<skill-dir>/scripts/convert_pdf.py" /absolute/path/report.pdf \
     --output /absolute/path/report.layout.md \
     --layout
   ```

   Compare with the rendered pages. Replace an existing result only with
   the user's overwrite authority. Do not install or replace a runtime
   library as part of troubleshooting without authorization.
4. If Korean OCR still omits or corrupts content, retry with `--force-ocr` only
   when the native text layer is the cause. For complex visual pages that remain
   unreliable, report the failing pages and offer a Docling or document-VLM
   comparison rather than silently switching tools or installing another
   parser.

## Finish

Finish only when the Markdown exists, is nonempty, passed representative source
checks, and the source PDF remains unchanged. Report the PDF and Markdown paths,
Xberg version, OCR or layout options used, physical/nonblank/blank page counts,
restored marker count, summarized parser warnings, any overwritten file
explicitly authorized by the user, and any pages or structures that remain
uncertain.
