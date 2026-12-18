# alexferl.com

Personal page.

## Development

Requires Go 1.27 or newer. The `pre-commit` target also requires
[pre-commit](https://pre-commit.com).

```sh
make help      # list available targets
make run       # run on http://localhost:8080
make run-tls   # run over TLS on https://localhost:8443
make test      # run tests
make audit     # go mod verify and govulncheck
make lint      # run golangci-lint
```
