# gopkgview-example-multi-main

This is a demo repository to reproduce an issue with `gopkgview` when working with multiple main packages in `cmd/`.

## Structure

- `go.mod`: The module definition.
- `pkg/hello`: A shared package used by all apps.
- `cmd/app1`: Main application 1.
- `cmd/app2`: Main application 2.
- `cmd/app3`: Main application 3.

Each app uses `logrus` to log a message including the string "Hello" from the shared package.

## Usage

1.  Run `docker compose up`.
2.  Open `http://localhost:8814`.

## Expected Behavior

The graph should show the dependencies of the applications.
