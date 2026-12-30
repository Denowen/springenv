# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-12-30

### Added
- Static scanner for Spring Boot `application*.yml`/`.yaml`, `bootstrap*.yml`/`.yaml`, and `application*.properties`/`bootstrap*.properties` files.
- Multi-document YAML (`---`) and `.properties` (`#---`) profile extraction via `spring.config.activate.on-profile` and legacy `spring.profiles`.
- Balanced-brace `${VAR:default}` parser supporting colons inside defaults, empty defaults, multiple placeholders per value, and nested placeholders.
- Java & Kotlin `@Value` scanner (including escaped `\${...}` and raw triple-quoted Kotlin strings) with comment extraction and SpEL `#{...}` manual-review warnings.
- Java (class, nested static class, record) & Kotlin (`class`, `data class`) `@ConfigurationProperties` scanner with Spring Boot relaxed binding, `@NotNull`/`@NotBlank`/`@NotEmpty` required detection, `@DefaultValue`, and YAML/properties cross-referencing.
- Built-in sensitive variable detection, hardcoded secret default masking, and `--strict-secrets` CI enforcement.
- Deterministic `.env.example` generator (`--group-by required|prefix|profile|none`).
- `README.md` Markdown table generator and marker updater (`<!-- springenv:start/end -->` and `<!-- env-table:start/end -->`).
- JSON output (`--format json`) and terminal summary table (`springenv scan`).
- Drift detection (`springenv check`) with CRLF normalization and GitHub Actions workflow annotations.
- Optional `.springenv.yml` configuration file support.
- Composite GitHub Action (`action.yml`), CI/release workflows, GoReleaser config, and demo Spring Boot project (`examples/spring-boot-demo`).
