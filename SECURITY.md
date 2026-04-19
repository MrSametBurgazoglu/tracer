# Security Policy

## Supported Versions

We currently support the following versions of Tracer:

| Version | Supported |
|---------|-----------|
| Latest main branch | Yes |
| v0.1.x | Yes |

Versions outside this range may not receive security updates.

## Reporting a Vulnerability

If you discover a security vulnerability in Tracer, please report it to us responsibly. We take security seriously and appreciate your help in identifying potential issues.

### How to Report

Please report vulnerabilities through one of these channels:

1. **GitHub Security Advisories (Preferred)**
   - Visit: https://github.com/MrSametBurgazoglu/tracer/security/advisories
   - Click "Report a vulnerability"
   - Follow the prompts to submit your report privately

2. **Email**
   - Send to: security@ (to be configured)
   - Include "Security Vulnerability" in the subject line

### What to Include

Please include as much of the following information as possible:

- A clear description of the vulnerability
- Steps to reproduce the issue
- Affected versions of Tracer
- Potential impact of the vulnerability
- Any suggested fixes or workarounds (if known)
- Your contact information if we need follow-up

### What to Expect

After receiving your report:

- **Initial Response**: We will acknowledge receipt within 48 hours
- **Investigation**: We will investigate the vulnerability, typically within 7 days
- **Resolution**: We will work on a fix and provide an estimated timeline
- **Disclosure**: We will coordinate with you on public disclosure timing
- **Credit**: We will credit you for the discovery (unless you prefer to remain anonymous)

### Disclosure Policy

We follow responsible disclosure practices:

- We will keep you informed throughout the process
- We will not publicly disclose the vulnerability until a fix is available
- We will credit you in the release notes and security advisory (with your permission)
- We aim to release a fix within 30 days of receiving the report for critical vulnerabilities

### Security Best Practices

When using Tracer, we recommend:

- Keep Tracer updated to the latest version
- Use strong authentication for database connections
- Restrict network access to the gRPC and HTTP ports
- Review and harden your PostgreSQL configuration
- Use HTTPS/TLS for all network communication in production
- Regularly review access logs and monitor for suspicious activity

### Dependencies

We regularly update our dependencies to address known security vulnerabilities. We recommend:

- Running `go mod tidy` and `cd web && npm audit` regularly
- Keeping Go and Node.js updated to supported versions
- Subscribing to security advisories for our dependencies

### Questions?

If you have questions about this security policy or need to report a non-vulnerability security concern, please open an issue or contact us directly.
