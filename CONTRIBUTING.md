# Contributing to Scrute

Start with a [bug](https://github.com/rejisterjack/scrute/issues/new?template=bug_report.yml), [feature proposal](https://github.com/rejisterjack/scrute/issues/new?template=feature_request.yml) or [documentation correction](https://github.com/rejisterjack/scrute/issues/new?template=documentation.yml). Small fixes can go straight to a pull request. For a public interface or storage change, discuss the compatibility plan first.

Read the [code of conduct](CODE_OF_CONDUCT.md). Send suspected vulnerabilities through the [private channel](https://github.com/rejisterjack/scrute/security/advisories/new).

## Find the right code

| Path | Responsibility |
| --- | --- |
| [`internal/gitdiff`](internal/gitdiff) | Staged and committed changes |
| [`internal/hook`](internal/hook) | Hook installation |
| [`internal/config`](internal/config) | Settings and exclusions |
| [`internal/review`](internal/review) | Prompt packing and response validation |
| [`internal/provider`](internal/provider) | Provider adapters |

[Configuration](README.md#configuration) · [Exit codes](README.md#exit-codes)

## Work locally

Fork the repository, clone your fork and create a topic branch from the current `dev` branch. Use `git fetch upstream dev` after adding `https://github.com/rejisterjack/scrute.git` as the upstream remote. Keep generated builds, real data and credentials out of the diff.

Go 1.27.4 or later and Git. Run the tests in a normal checkout without any provider keys.

```sh
go vet ./...
go test -race -count=1 ./...
go build ./...
```

See the [verification guide](docs/status/RELEASE_VERIFICATION.md) for integration prerequisites and additional checks. For documentation changes, run the edited examples with synthetic inputs and follow the changed links.

## Test the change

Stage one change and commit another. Check that the hook and staged review select the correct diff, that excluded files stay out and that invalid replies cannot become findings.

## Submit for review

1. Run `git diff --check` and inspect the staged files with `git diff --cached`.
2. Open a focused pull request against `dev`. Include the previous behavior, the new result and the commands you ran. State which checks still need another environment.
3. Explain how existing users can upgrade and roll back changes to configuration, data or public interfaces. Update the [changelog](CHANGELOG.md) for user-visible behavior.

Keep changes under the existing project license, [MIT](LICENSE). Maintainers handle promotion to `main` and publication.
