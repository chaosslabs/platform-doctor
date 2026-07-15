# Runbook

## Ownership

`platform-doctor` is an open-source Chaoss Labs CLI for checking repository and platform health risks.

## Development

Run the test suite before publishing changes:

```sh
go test ./...
go vet ./...
```

## Release

Build the CLI locally:

```sh
go build ./cmd/platform-doctor
```

Tag releases from a clean main branch once the report format and checks are ready for users.

## Rollback

If a release ships a bad check or report regression, rollback by reverting the offending commit on `main` and publishing a patch release. If a tag was created prematurely, leave the tag history intact and publish the corrected version as the next patch tag.

## Debugging

Use fixtures to reproduce checker behavior:

```sh
go run ./cmd/platform-doctor scan testdata/risky-repo --output -
go run ./cmd/platform-doctor scan testdata/healthy-repo --output -
```
