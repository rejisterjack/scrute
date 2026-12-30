# Scrute security policy

[Submit a private vulnerability report](https://github.com/rejisterjack/scrute/security/advisories/new) to the maintainers. Keep the details out of public issues and pull requests while the problem is under review.

## When to report privately

A file excluded from review is sent upstream or the CLI exposes an API key. These are examples of potential security issues. If you are uncertain about the impact, use the private channel.

## What to include

- The affected version or commit, operating environment and relevant settings.
- What access you already had, what you expected and what happened.
- Minimal steps using synthetic data on a system you control, plus any known mitigation.

Exclude API keys, proprietary patches, confidential review text, private repository names and author details. If a real credential was exposed, revoke or rotate it and remove the sensitive material from any shared logs.

## Safe operation

The selected provider receives the chosen diff and surrounding context. Review exclusions before use and use the local HTTP fixtures for tests.

For ordinary defects, use the [support guide](SUPPORT.md). Include the affected release even when you tested the latest commit, so maintainers can assess which versions need attention.
