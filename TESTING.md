UniFi Protect AQ Metrics: Testing
=================================
The Go tests use mock servers and fake data, so they never need a real console.

Testing Requirements
--------------------
All code tested must follow these testing rules:

1. Unless there is a compelling reason, functions must have reasonable tests using `go test`.
2. Changes to how the console is polled must also be tested against a real UniFi Protect console with a real `UP-AirQuality` sensor, since the private API isn't documented.
3. Never put real credentials, sensor names or console addresses in tests.
4. Code should pass `pre-commit` checks.

pre-commit
----------
This repo uses [pre-commit](https://pre-commit.com/) to manage some pre-commit hooks automatically.
In order to use the hooks, make sure you have `pre-commit`, and `go` in your `$PATH`.
Once in your path you should run `pre-commit install` in order to configure it. If you push commits that fail pre-commit, your PR will
not be merged.

Local Docker
------------
You can build and run the container from your checkout. Write a `config.json` in the root of the repo with mode `0400`, then run:

```shell
docker build -t localhost/upaqmetrics:test .
docker run --rm -p 127.0.0.1:9090:9090 -v ./config.json:/config/config.json:ro localhost/upaqmetrics:test
```

`config.json` is ignored by git and is never copied into the container image.

Golang tests
------------
Run all of the tests with:

```shell
go test ./...
```

Return to [README](README.md)
