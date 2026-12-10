# HTTPS JSON report

Run or test the bundled response without network access:

```sh
nutria examples/https_json/main.nutria
nutria test examples/https_json/main.nutria
```

On the native CLI, pass a URL after the script name and grant the hostname
before it:

```sh
nutria --allow-net=api.github.com examples/https_json/main.nutria https://api.github.com/repos/nutria-lang/nutriac
```

Both paths print the same two fields. The playground uses the bundled file
and never makes live network requests.


Tests call the same URL with different per-test fixtures: a successful
response, malformed response bytes, and a simulated timeout. Run still uses
the bundled file when no URL is supplied. To try the exact-URL guardrail,
change the URL in `FetchFixture` and click Test; the affected tests fail at
the call site instead of sending a request.
