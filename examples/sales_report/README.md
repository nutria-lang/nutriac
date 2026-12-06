# Run the sales report on your data

Use a built Nutria binary and this report directory. No Go installation is
needed once you have the binary. From the repository root, the default and
alternate input can be run without editing any code:

```sh
./nutria examples/sales_report/main.nutria
./nutria examples/sales_report/main.nutria january.json
```

The second command writes exactly one JSON object to stdout:

```json
{"orders":2,"total_cents":4600}
```

Put a new UTF-8 JSON file under the report directory. It should contain
an array of objects with integer `cents` fields, for example
`[{"cents":1200},{"cents":3400}]`. Give its relative path after
`main.nutria` and quote filenames with spaces. Paths are relative to the
report directory, **not** the shell's working directory. Omitting the
filename uses `orders.json`. A `settings.json` file in the report directory
can supply an integer `adjustment_cents`; when it is absent the adjustment
is zero.

On a missing or invalid input, or invalid settings, stdout is empty,
diagnostics go to stderr, and the exit status is nonzero. To check or pipe
the output without mixing it with diagnostics:

```sh
./nutria --diagnostic-format=json examples/sales_report/main.nutria january.json > report.json
```

Pass interpreter options before the script name. Arguments after it are
handed to the script.
