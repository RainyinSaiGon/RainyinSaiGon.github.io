title: Mini Vault
summary: Follow a versioned secret through storage, retrieval and an audit record.
category: Data & security
stack: Python, FastAPI, SQLite
image: /images/projects/mini-vault.webp
code: https://github.com/RainyinSaiGon/CSC15001_Computer-Security
demo:
featured: false
---
## Two ways to use a secret

Our course project has a versioned key-value store and a service for encryption and signing. Applications can ask the service to perform an operation without receiving the raw key.

## An activity record

Stored secrets are encrypted on disk. A tamper-evident audit log records activity so operations can be traced over time.
