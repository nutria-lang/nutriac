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
