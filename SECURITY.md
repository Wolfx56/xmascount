# Security Policy

Xmascount handles expenses, shares and authentication sessions. Please report
any vulnerability responsibly and **never in a public issue**.

## Supported versions

Security fixes are applied to `main` and to the latest published release
(tag or Docker image).

## Reporting a vulnerability

Use the **GitHub private advisory**:

<https://github.com/Wolfx56/xmascount/security/advisories/new>

Please include:

- a description of the issue and its impact;
- reproduction steps or a proof of concept;
- the affected version or commit;
- your environment (binary, Docker, `make dev`, `none` or `oidc` mode).

Do not open a public issue and do not publish details before a fix or
workaround has been discussed.

## Scope

Areas of particular concern:

- OIDC authentication, HttpOnly sessions and the CSRF (`Origin`) check;
- permissions (admin, last active admin, archiving);
- gift and gift idea hiding;
- financial invariants (`Σ shares = amount`, `Σ balances = 0`);
- access to the SQLite database and backup files.

## Out of scope

- Development credentials (`alice`/`bob`, `admin`/`admin`,
  `dev-xmascount-secret`): they are public and strictly reserved for local
  development.
- `XMAS_AUTH_MODE=none`: a development mode that creates an implicit
  administrator. Using it in production is a configuration error.
- Automated analysis reports without demonstrated impact.

## Commitment

The project is maintained on a volunteer basis: there is no SLA, but serious
reports are handled as a priority and credit is given where possible.
