package com.example.demo.config

import jakarta.validation.constraints.NotBlank
import org.springframework.beans.factory.annotation.Value
import org.springframework.boot.context.properties.ConfigurationProperties

@ConfigurationProperties(prefix = "app.notifications")
data class NotificationProperties(
    /** Default Slack channel for alerts */
    @NotBlank
    val slackChannel: String,
    /** Number of retry attempts for failed notifications */
    val maxRetries: Int = 3
)

class SlackNotifier(
    /** Slack incoming webhook URL */
    @Value("\${SLACK_WEBHOOK_URL}")
    private val webhookUrl: String
)
