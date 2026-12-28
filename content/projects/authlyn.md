title: Authlyn
summary: Sign in with OpenID Connect, review permissions and trace account activity.
category: Data & security
stack: Spring Boot, React, PostgreSQL, Redis
status: In progress
image: /images/projects/authlyn-overview.webp
code: https://github.com/RainyinSaiGon/Authlyn
demo:
featured: true
thumbnail: /images/projects/authlyn-card.webp
alt: Authlyn sign-in platform homepage with a quickstart link and fingerprint illustration.
screen: /images/projects/authlyn-consent.webp | The consent screen separates permissions already granted from new requests.
screen: /images/projects/authlyn-admin.webp | The admin overview pairs sign-in trends with recent account activity.
---
## Before granting access

When an app requests access, Authlyn shows which account is signed in, what the app wants to read and which permissions it already has. The user can allow or deny the request.

## After sign-in

Users can enable two-step verification and revoke sessions. Administrators can investigate activity in the audit log. The Spring Boot service also supports scoped API keys and signed webhooks.
