package com.example.demo.config;

import jakarta.validation.constraints.NotBlank;
import org.springframework.boot.context.properties.ConfigurationProperties;

@ConfigurationProperties(prefix = "app.mail")
public class MailProperties {

    /** Outgoing SMTP server hostname */
    @NotBlank
    private String smtpHost;

    /** Outgoing SMTP port */
    private int smtpPort;

    /** Optional SMTP API key */
    private String apiKey;
}
