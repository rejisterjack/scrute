# Scrute

Review staged changes or a Git push with Claude or GPT. Scrute runs locally and sends the selected diff and context to your provider.

[Get started](#install) · [Contribute](CONTRIBUTING.md) · [Get help](SUPPORT.md) · [Changelog](CHANGELOG.md) · [Security](SECURITY.md)

Use your own API key. The CLI reports findings by file, line and severity. Check the [configuration](#configuration) before reviewing private code.

Scrute is not a substitute for human review, a hosted PR bot, or a security scanner.

## Install

Go:

```sh
go install github.com/rejisterjack/scrute@latest
```

Prebuilt binaries for Linux, macOS, and Windows (amd64 and arm64) are attached to [GitHub releases](https://github.com/rejisterjack/scrute/releases). The static home page at [scrute.rejisterjack.com](https://scrute.rejisterjack.com) is the `site/` folder served by Vercel; no Scrute backend exists.

## Review a change

1. Set a key: `export ANTHROPIC_API_KEY=...` or `export OPENAI_API_KEY=...`
2. Stage changes with `git add`
3. Run `scrute` at the repository root
4. Fix what matters, then push

```sh
git add .
scrute
scrute --provider openai
scrute --format markdown --out REVIEW.md
```

`scrute init` writes a `.scrute.yaml`. `scrute hook install` adds an opt-in pre-push hook that reviews each branch update git is about to send (`base..head`, not the index). A non-zero exit aborts the push. Tag updates and branch deletes are skipped. A new branch is reviewed against the merge-base with `main` or `master` when that commit is a real ancestor, and against an empty tree otherwise. Re-run `scrute hook install` after you move the binary; the hook stores the absolute path it was given. `git push --no-verify` skips the hook. `scrute hook uninstall` removes that hook and leaves any other hook alone. On Windows the hook is a POSIX shell script and runs under Git for Windows. It does not run in cmd.exe. The Windows zip from the release is the scrute binary the hook runs.

`scrute --range BASE..HEAD` reviews that commit range the same way the hook does. A three-dot range is rejected so the diff is the two trees, not a merge-base guess.

## Example

```text
$ scrute
scrute  anthropic/claude-sonnet-5-5

Summary
  The change removes initialization before the map assignment.

Critical
  internal/pay.go:42  Nil map assignment
    m[k] = v panics when m is nil.

Warning
  main.go:10  Ignored error
    WriteTo error is discarded.

1 critical, 1 warning
```

That transcript is the real terminal layout. The findings are an example of the shape, not a recorded model call. Golden fixtures under `internal/render/testdata/` lock the renderer only—they are not a quality benchmark for model reviews.

## Configuration

`.scrute.yaml` in the repository root. A missing file uses these defaults:

```yaml
provider: anthropic          # anthropic | openai
model: ""                    # empty uses the built-in default for the provider
strictness: balanced         # lenient | balanced | strict
context_lines: 40
max_diff_bytes: 200000
fail_on: warning             # none | suggestion | warning | critical
exclude:
  - ".env"
  - ".env.*"
  - "**/*.pem"
  - "vendor/**"
  - "node_modules/**"
  - "dist/**"
```

Flags `--provider`, `--model`, and `--strictness` override the file for one run. An `exclude` list in the file replaces the defaults, so copy the entries you still want. Binaries and gitlinks are never sent. A whole `**` path segment matches zero or more directories, including inside patterns such as `apps/**/generated/**`. Unknown settings, malformed globs and multiple YAML documents fail before model access.

Strictness only changes the prompt. `lenient` asks for likely bugs and security mistakes. `balanced` adds correctness and API misuse. `strict` also asks for maintainability notes.

Default models are `claude-sonnet-5-5` and `gpt-5.4`. Set `model` when you want a different id. The Anthropic request uses JSON schema output. Current Claude models reject a forced tool call, so an older id has to support that output format.

Keys are read only from the environment and are stripped from error text. `SCRUTE_ANTHROPIC_BASE_URL` and `SCRUTE_OPENAI_BASE_URL` are optional. Set one only to point that provider at a proxy you trust; the key is sent there.

## Exit codes

- `0` — review finished, and nothing is at or above `fail_on`
- `1` — review finished, with issues at or above `fail_on`
- `2` — usage, git, or config error, or a text file was omitted because it exceeded `max_diff_bytes`
- `3` — the model request failed, or the response was still not a valid review after one retry

`NO_COLOR` or `TERM=dumb` turns off ANSI color. `--verbose` prints the files sent and the token counts. It does not print the key.

## Limits

Large diffs are split by file and reviewed in chunks. Each finding must reference a file in that chunk and an existing staged line (original line for a deletion), or line zero for a file-wide issue. Missing fields, invalid anchors or malformed reviews trigger one retry and then exit 3 without printing the raw reply. A valid line reference does not establish correctness. A single file bigger than `max_diff_bytes` is omitted and the command exits `2` when that was the only reason to fail, so a pre-push hook does not treat an unread file as clean. Raise the limit or review that file yourself. A text blob larger than 32 MiB is omitted the same way. A binary blob larger than that is skipped after an 8 KiB sniff and is not loaded whole.

### Review quality honesty

Review quality depends on the model, the prompt, and how much context fits in the request. Scrute does not grade itself, does not claim recall against a labeled bug corpus, and does not replace human review or a security scanner. Treat `critical` / `warning` / `suggestion` as model opinion with file:line anchors—useful for catching obvious mistakes before push, not as a proof of correctness. Changing `strictness` only changes the prompt; it does not calibrate a score. Provider tests hit a local HTTP stub; they do not assert that live Claude or GPT findings are good.

## Development

```sh
go test -race ./...
```

GitHub Actions runs the race tests, `golangci-lint`, and `govulncheck` only on a push to `main`. A pull request, `dev`, any other branch, a tag push, a schedule, and a manual run do not start CI or CD. Provider tests use a local HTTP server. A production publish runs on that same push when the commit subject starts with `release: v` and a version (`release: v1.2.3`). Any other push to `main` runs checks only. The Vercel site builds only for `main`, and that build is production.

Publication requires the [CI checks](.github/workflows/ci.yml) to pass on the same main branch commit.

## License

MIT. See [LICENSE](LICENSE).

## Community

[Report a bug](https://github.com/rejisterjack/scrute/issues/new?template=bug_report.yml) · [Request a feature](https://github.com/rejisterjack/scrute/issues/new?template=feature_request.yml) · [Improve the docs](https://github.com/rejisterjack/scrute/issues/new?template=documentation.yml)

Read the [contribution guide](CONTRIBUTING.md) and [code of conduct](CODE_OF_CONDUCT.md). For sensitive findings, [report privately](https://github.com/rejisterjack/scrute/security/advisories/new).

[Release verification](docs/status/RELEASE_VERIFICATION.md) · [Project status](docs/status/PROJECT_STATUS_REPORT.md) · [MIT](LICENSE)
