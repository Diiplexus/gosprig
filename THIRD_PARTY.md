# Third-party notices

Lite is MIT licensed. See [LICENSE](LICENSE). This file records bundled assets and Go modules used by Lite.

## Bundled in this repository

### HTMX 2.0.4

- File: `web/static/js/htmx.min.js`
- License: Zero-Clause BSD (0BSD)
- Project: https://htmx.org / https://github.com/bigskysoftware/htmx
- The minified file does not include a license header. The 0BSD text is reproduced in `web/static/js/HTMX-LICENSE`.

### Tailwind CSS 3.4.17 (generated output)

- File: `web/static/css/app.css`
- License: MIT
- Copyright (c) Tailwind Labs, Inc.
- Project: https://tailwindcss.com
- The generated CSS includes the banner `tailwindcss v3.4.17 | MIT License | https://tailwindcss.com`. The Tailwind standalone CLI is downloaded at build time and is not committed.

### Fonts and icons

- No font files are bundled. CSS uses system stacks (`ui-sans-serif`, `system-ui`, `ui-monospace`, and similar).
- Favicon, Apple touch icon, and Open Graph images in `web/static/` are first-party gosprig artwork, not a third-party icon pack.

## Go modules

These modules are declared in `go.mod` / `go.sum`. They are downloaded by the Go toolchain; their sources are not vendored in this repository.

| Module | Version | License |
|---|---|---|
| github.com/a-h/templ | v0.2.793 | MIT, Copyright (c) 2021 Adrian Hesketh |
| github.com/jackc/pgx/v5 | v5.7.2 | MIT, Copyright (c) 2013-2021 Jack Christensen |
| github.com/jackc/pgpassfile | v1.0.0 | MIT, Copyright (c) 2019 Jack Christensen |
| github.com/jackc/pgservicefile | v0.0.0-20240606120523-5a60cdf6a761 | MIT, Copyright (c) 2020 Jack Christensen |
| github.com/jackc/puddle/v2 | v2.2.2 | MIT, Copyright (c) 2018 Jack Christensen |
| github.com/pressly/goose/v3 | v3.22.1 | MIT, Liam Staskawicz, Vojtech Vitek, Michael Fridman |
| github.com/mfridman/interpolate | v0.0.2 | MIT, Buildkite Pty Ltd and Michael Fridman |
| github.com/sethvargo/go-retry | v0.3.0 | Apache-2.0 |
| go.uber.org/multierr | v1.11.0 | MIT, Copyright (c) 2017-2021 Uber Technologies, Inc. |
| golang.org/x/crypto | v0.31.0 | BSD-3-Clause, The Go Authors |
| golang.org/x/sync | v0.10.0 | BSD-3-Clause, The Go Authors |
| golang.org/x/text | v0.21.0 | BSD-3-Clause, The Go Authors |

Apache-2.0 requires preserving the license text when redistributing that module. This repository does not vendor `go-retry`; `go mod download` fetches it with its upstream `LICENSE`.
