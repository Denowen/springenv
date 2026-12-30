# Security Policy

## Supported Versions

| Version | Supported |
| :--- | :---: |
| `0.1.x` | Yes |

## Reporting a Vulnerability

Please **do not** report security vulnerabilities through public GitHub issues.

Instead, report them privately using
[GitHub Security Advisories](https://github.com/Denowen/springenv/security/advisories/new).

Please include:
- A clear description of the issue and potential impact
- Steps to reproduce or a minimal Spring Boot snippet (with dummy values only — never real secrets)
- The `springenv` version and OS where you reproduced the issue

We aim to acknowledge reports within **72 hours** and provide a fix or mitigation plan as quickly as possible.

## Security Design Principles

`springenv` is designed to be secret-safe by default:
- It runs **100% statically** without executing Spring Boot applications or build scripts.
- It **never opens** real `.env` or `.env.*` files.
- It detects sensitive variable names (`SECRET`, `PASSWORD`, `TOKEN`, `KEY`, etc.) and masks hardcoded default values across generated `.env.example` and Markdown output.
- Its GitHub Action passes all inputs via environment variables to avoid shell script injection.
