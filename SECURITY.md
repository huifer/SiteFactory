# Security Policy

## Supported versions

Security fixes target the latest `main` branch and the latest tagged release.

## Reporting a vulnerability

Please do not open a public issue for a suspected vulnerability. Use GitHub's private security advisory flow when enabled, or contact the repository maintainers privately.

Include:

- affected version or commit;
- reproduction steps;
- impact;
- a suggested mitigation if available.

## Security boundaries

- Pi extensions execute with the operating system permissions of the Pi process. Review `.pi/extensions/sitefactory.ts` before enabling it.
- Build tasks run only commands in the configured allowlist and write only inside the project workspace.
- Provider credentials come from environment variables and must never be placed in SQLite evidence values, logs, commits or screenshots.
- The default API is intended for local/self-hosted use. Put it behind authentication and a TLS terminating proxy before exposing it to a network.
