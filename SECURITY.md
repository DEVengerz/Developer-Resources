# Security Policy

## Supported Versions

Only the latest version of the API and its generated static endpoints (api/v1/) are actively maintained and supported with security updates.

| Version | Status | Supported |
| --- | --- | --- |
| v1 (main branch) | Active | Supported :white_check_mark: |
| Legacy / Unreleased | Deprecated | Not Supported :x: |

## Scope and Threat Model

Because **Developer-Resources** is an open-source curated directory exposed via a public static JSON API and embeddable widgets, security issues generally fall into the following categories:

- **Malicious or Compromised Links**: External resource URLs redirecting to phishing sites, malware, or compromised domains.
- **Data Injection / XSS**: Malicious payloads embedded inside resource titles, descriptions, or tags that could affect downstream consumers or the DEV.to widget.
- **Build and CI/CD Pipeline Vulnerabilities**: Exploits in the data validation scripts or GitHub Actions workflows.

## Reporting a Vulnerability

We take the security of our community and downstream API consumers seriously. Please do not open a public GitHub Issue for security vulnerabilities.

Instead, please report security concerns privately using one of the following methods:
- **GitHub Private Vulnerability Reporting**: Go to the repository's Security tab and click "Report a vulnerability" (preferred).
- **Direct Maintainer Contact**: Reach out privately to the repository maintainer (@FrancisTRdev - https://dev.to/francistrdev) via DEV.to direct message if private reporting is unavailable.
  
## What to Include in Your Report

To help us triage and resolve the issue quickly, please include:

1. **Type of issue** (e.g., malicious URL, XSS payload in JSON data, workflow vulnerability).
2. **Affected file or endpoint** (e.g., `data/frontend.json` or `api/v1/resources.json`).
3. **Steps to reproduce** or a proof-of-concept demonstrating the impact.
4. **Suggested remediation** (if you have one).

## Response Timeline and Disclosure Policy

- **Acknowledgment**: You will receive a confirmation within **48 to 72 hours**.
- **Assessment and Fix**: Once verified, we will work on a patch (such as removing a compromised URL or hardening validation rules) and notify you once deployed.
- **Coordinated Disclosure**: Please allow us reasonable time to resolve the issue before disclosing it publicly.

Thank you for helping keep **Developer-Resources** safe for the community!