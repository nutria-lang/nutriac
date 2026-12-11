# Summarize a SARIF report

Run the example with native Nutria:

```bash
nutria docs/language/examples/sarif_summary/main.nutria < report.sarif
```

It counts findings by rule across every run. It does not load the whole report
as one String or emit a rewritten SARIF document. It prints the summary only
after successful traversal, so a malformed tail does not look like a complete
summary. This is a path-based reader, not a full SARIF schema validator.
