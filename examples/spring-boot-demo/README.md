# Spring Boot Demo

Sample Spring Boot project (YAML, multi-document profiles, `.properties`, Java `@Value`, `@ConfigurationProperties`, and Kotlin `data class`) used to demonstrate and test `springenv`.

## Environment Variables

<!-- springenv:start -->
| Variable | Required | Default | Profiles | Source | Description |
| :--- | :---: | :--- | :--- | :--- | :--- |
| `APP_MAIL_API_KEY` | No | — | `default` | `MailProperties.java:17` | Optional SMTP API key |
| `APP_MAIL_SMTP_HOST` | Yes | — | `default` | `MailProperties.java:11` | Outgoing SMTP server hostname |
| `APP_MAIL_SMTP_PORT` | No | `587` | `default` | `MailProperties.java:14` | Outgoing SMTP port |
| `APP_NOTIFICATIONS_MAX_RETRIES` | No | `3` | `default` | `NotificationProperties.kt:13` | Number of retry attempts for failed notifications |
| `APP_NOTIFICATIONS_SLACK_CHANNEL` | Yes | — | `default` | `NotificationProperties.kt:11` | Default Slack channel for alerts |
| `CACHE_HOST` | No | `${REDIS_HOST:localhost}` | `default` | `application.yml:11` | — |
| `DB_HOST` | No | `localhost` | `default` | `application.yml:6` | PostgreSQL database connection URL |
| `DB_NAME` | No | `orders` | `default` | `application.yml:6` | PostgreSQL database connection URL |
| `DB_PASSWORD` | Yes | — | `default` | `application.yml:8` | Required database password |
| `DB_POOL_SIZE` | No | `20` | `prod` | `application.yml:25` | Production connection pool size |
| `DB_PORT` | No | `5432` | `default` | `application.yml:6` | PostgreSQL database connection URL |
| `DB_USERNAME` | No | `postgres` | `default` | `application.yml:7` | — |
| `DEV_SEED_DATA` | No | `true` | `dev` | `application-dev.yml:4` | Seed sample data on startup in development |
| `ENABLE_BETA_FEATURES` | No | `false` | `local` | `application-local.properties:2` | Enable experimental beta features locally |
| `METRICS_API_KEY` | No | *(masked)* | `prod` | `application.yml:27` | — |
| `REDIS_HOST` | No | `localhost` | `default` | `application.yml:11` | — |
| `REDIS_URL` | No | `redis://localhost:6379` | `default` | `application.yml:10` | — |
| `SLACK_WEBHOOK_URL` | Yes | — | `default` | `NotificationProperties.kt:18` | Slack incoming webhook URL |
| `STRIPE_API_KEY` | Yes | — | `default` | `PaymentService.java:10` | Stripe secret API key for payment processing |
| `STRIPE_TIMEOUT_MS` | No | `5000` | `default` | `PaymentService.java:14` | HTTP timeout for Stripe API requests in milliseconds |
<!-- springenv:end -->
