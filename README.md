# go-api-template

Replace this with the mini bio of the app, told from inside its own universe.

A homelab API in Go, **with no front end**: `/healthz`, `/version`, a non-root distroless image, CI, and a release
that publishes the image and deploys it. Apps with pages start from
[go-app-template](https://github.com/frankjuniorr/go-app-template) instead.

## New app

The `create-app` Kestra flow of the homelab does it (type "backend only").

`just run`, `just test` and `just image` work locally. `just release X.Y.Z` publishes a version.
