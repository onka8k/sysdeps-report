# sysdeps-report

`sysdeps-report` walks a binary tree and reports the shared libraries each ELF executable or library declares as needed. It is intended for quick dependency audits where `ldd` output is hard to compare across many files.

## Why
- One row per binary/library dependency.
- Missing-only mode focuses on unresolved sonames.
- CSV export for spreadsheets and diffable reports.
- No cgo and no calls into the dynamic linker.

## Behaviour
- Scans regular files under the given path and opens ELF metadata with Go's debug/elf package.
- Reads `DT_NEEDED` entries; non-ELF files are skipped.
- Resolves names against the binary directory, `--library-path`, `LD_LIBRARY_PATH`, and common system library directories.
- `--missing-only` drops dependencies that resolve to an existing file.
- Output is sorted by binary path and library name.

## Usage
```sh
go run . bin/ --missing-only
go run . bin/ --format csv > deps.csv
go run . bin/app --library-path /opt/app/lib --format csv
```

Text output uses space-separated columns: binary, library, status, and resolved path when found. CSV output uses the header `binary,library,status,resolved`.

## Edge cases
- Absolute `DT_NEEDED` entries are checked directly.
- A library is considered present when the resolved path is a regular file.
- Static binaries produce no rows.
- Symlinked library directories are followed by `os.Stat`.
- Permission errors while walking a tree are returned to the caller.

## Limits
This is a reporter, not a dynamic linker. It does not evaluate `$ORIGIN`, glibc hwcaps, or linker cache configuration, so use it as a fast audit rather than a replacement for `ldd`.

## Tests
```sh
go test ./...
```
