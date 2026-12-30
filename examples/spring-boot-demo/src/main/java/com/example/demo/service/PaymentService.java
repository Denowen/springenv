package com.example.demo.service;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

@Service
public class PaymentService {

    /** Stripe secret API key for payment processing */
    @Value("${STRIPE_API_KEY}")
    private String stripeApiKey;

    /** HTTP timeout for Stripe API requests in milliseconds */
    @Value("${STRIPE_TIMEOUT_MS:5000}")
    private long timeoutMs;

    // Complex SpEL expression flagged for manual review by springenv
    @Value("#{systemProperties['user.timezone'] ?: 'UTC'}")
    private String timezone;
}
