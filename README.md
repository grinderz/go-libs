# Go Libs

Shared Go packages for command-line tools and services. Import the packages
you need under `github.com/grinderz/go-libs`. The module declares Go 1.26.0.

## Terminal output

`libterm.AutoColor()` enables ANSI styles when stdout is a character device,
`NO_COLOR` is empty and `TERM` differs from `dumb` (case-insensitive).
Piping this example to another command produces plain text.

```go
package main

import (
	"fmt"

	"github.com/grinderz/go-libs/libterm"
)

func main() {
	style := libterm.New(libterm.AutoColor())
	fmt.Println(style.Green("OK"), style.Bold("Backup complete"))
}
```

Use `libterm.New(true)` to force styles or `libterm.New(false)` to disable them.

## Request logging

Store fields in a context with `zfield.Context`. Downstream code can attach
them to any Zap logger with `zfield.WithContext`.

```go
package main

import (
	"context"

	"github.com/grinderz/go-libs/libzap/zfield"
	"go.uber.org/zap"
)

func main() {
	ctx := zfield.Context(context.Background(), zap.String("request_id", "abc"))
	log := zfield.WithContext(ctx, zap.NewExample())
	log.Info("request completed", zap.Int("status", 200))
}
```

## Packages

| Package | Use |
| --- | --- |
| `libterm` | Apply optional ANSI colors, bold and dim styles to strings. |
| `libzap` | Configure Zap, store loggers in contexts and adapt Zap to slog, Badger and Temporal. |
| `libzap/zfield`, `libzap/zerr` | Carry log fields in contexts or attach them to wrapped errors. |
| `libctx` | Define context keys and report missing values. |
| `liberrors` | Create and identify errors for failed casts and invalid inputs. |
| `info` | Read a snapshot of build and runtime metadata. |
| `libmaxprocs` | Set `GOMAXPROCS` from a CPU quota or an explicit value. |
| `libsync` | Log how long locks are held and how long wait groups block in debug mode. |
| `libenum` | Parse and marshal integer enums that reserve zero for unknown values. |
| `libmap` | Collect unique strings and print them in sorted order. |
| `libbytes` | Join byte slices into a fixed-size buffer. |
| `libos` | Check whether a path or directory exists. |
| `libio` | Copy a stream to disk, write gzip or unpack gzip and XZ with a size limit. |
| `librandom` | Generate a hex string from a given number of random bytes. |
| `librsa` | Work with raw RSA key components and PKCS#1 v1.5 type 1 blocks. |
| `patcher` | Find byte patterns across read boundaries and overwrite bytes at specified file offsets. |
| `patcher/cpiopatcher`, `patcher/cpiopatcher/libcpio` | Patch gzip or XZ payloads with an optional leading CPIO archive. |

The CPIO patcher requires equal-length replacements and checks the expected
match count. It accepts up to 500 MiB of decompressed data and writes changed
payloads as gzip, including when the input was XZ.

## Development

```sh
make test                 # Run script checks and Go tests with the race detector
make test.repeat          # Repeat tests in shuffled order
make test.coverage        # Write artifacts/coverage.html and check the threshold
make test.docker          # Run tests on Debian
make test.docker.alpine   # Run tests on Alpine with musl
make help                 # List all targets
```

After editing enum definitions, run `make go.generate` to refresh the
`String` methods with the module's `stringer` tool. CI checks the generated
files for changes.
