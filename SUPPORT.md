# Getting help with Scrute

Start with the [setup guide](README.md#install). [Configuration](README.md#configuration) · [Exit codes](README.md#exit-codes)

## Choose a channel

| Situation | Where to go |
| --- | --- |
| Setup question | Search [open and closed issues](https://github.com/rejisterjack/scrute/issues?q=is%3Aissue) or [ask a question](https://github.com/rejisterjack/scrute/issues/new?template=question.yml). |
| Missing instructions | [Report a documentation issue](https://github.com/rejisterjack/scrute/issues/new?template=documentation.yml) with the affected page and step. |
| Reproducible failure | [File a bug report](https://github.com/rejisterjack/scrute/issues/new?template=bug_report.yml) with a version and a small example. |
| Missing behavior | [Request a feature](https://github.com/rejisterjack/scrute/issues/new?template=feature_request.yml) and explain how to test it. |
| Possible security issue | [Report it privately](https://github.com/rejisterjack/scrute/security/advisories/new). See the [security policy](SECURITY.md). |

## Prepare an example

State the Git version, provider, model, output format and exit status. Recreate the change in a tiny throwaway Git repository.

Use separate test data. Remove API keys, proprietary patches, confidential review text, private repository names and author details. Review screenshots, terminal history and file names before posting.

The [verification record](docs/status/RELEASE_VERIFICATION.md) distinguishes local checks from hosted services. For a self-hosted outage, check the installed revision and deployment logs with your operator before sharing a sanitized reproduction.
