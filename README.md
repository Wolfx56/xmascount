# Xmascount

[![CI](https://github.com/Wolfx56/xmascount/actions/workflows/ci.yml/badge.svg)](https://github.com/Wolfx56/xmascount/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Collect gifts, shared expenses and Christmas meals — a self-hosted,
single-family app built with Go, Vue and SQLite.

Le tricount des cadeaux et des repas de Noël en famille.

Xmascount remplace le tableur de fin d'année : cadeaux, frais annexes,
répartition des dépenses, remboursements et planning des repas, dans une
interface aux couleurs de Noël.

> **Périmètre** : projet personnel, pensé pour une seule famille, une seule
> instance et un seul Noël à la fois (pas de multi-années ni de multi-tenant).

## Fonctionnalités

- **Cadeaux** — liste, prix, un ou plusieurs destinataires, compte partagé
  (deux payeurs à 50/50), participants et confidentialité.
- **Idées cadeaux** — liste d'idées sans montant, masquée au destinataire, transformable en cadeau.
- **Frais annexes** — décoration, transport, boissons, emballage…
- **Récapitulatif** — soldes par membre et remboursements suggérés.
- **Repas** — sections par jour, repas, plats et membre assigné.
- **Famille** — membres, rôles, liaison Keycloak, archivage.

> État actuel : les six onglets sont fonctionnels, avec répartition égale ou
> personnalisée, cadeaux masqués pour préserver les surprises (un destinataire
> qui paie ou participe peut acheter pour soi), idées cadeaux
> secrètes pour leur destinataire, calcul des soldes en centimes, planning des
> repas, tests Go et Vitest, CI GitHub Actions. Voir
> [`doc/specification.md`](doc/specification.md).

## Stack

- **Backend** : Go 1.26, Gin, SQLite (`modernc.org/sqlite`, pur Go), Keycloak
  OIDC (BFF + sessions HttpOnly).
- **Frontend** : Vue 3, Vite, TypeScript, Tailwind CSS 4, shadcn-vue, Pinia.
- **Déploiement** : un binaire unique avec le front embarqué, ou une image
  Docker distroless.

## Démarrage rapide

Prérequis : Go 1.26+, Node 24 (ou 22.12+), pnpm 10+, Docker (optionnel, pour
Keycloak).

```bash
make env          # crée .env depuis .env.example
make deps         # dépendances Go + front
make dev          # serveur Go :8080 + Vite :5173
```

Ouvrir <http://localhost:5173>. Par défaut `XMAS_AUTH_MODE=none` : un membre
« Dev » administrateur est créé, aucun Keycloak n'est nécessaire.

### Avec Keycloak

```bash
make keycloak-up   # Keycloak sur http://localhost:8081, realm XMASCOUNT importé
make dev-oidc      # serveur Go + Vite avec OIDC
```

Comptes de développement :

| Utilisateur | Mot de passe | Rôle |
|---|---|---|
| `alice` | `alice` | admin |
| `bob` | `bob` | membre |

Console Keycloak : <http://localhost:8081> (`admin` / `admin`). Ces
identifiants sont réservés au développement local.

### Binaire de production

```bash
make build
make run
```

`make run` construit le front, l'embarque dans `bin/xmascount` et sert
l'application sur <http://localhost:8080>. Pour un déploiement OIDC, renseigner
`XMAS_BASE_URL`, `XMAS_OIDC_*` et passer `XMAS_AUTH_MODE=oidc`.

## Configuration

Toutes les variables sont décrites dans [`.env.example`](.env.example) et dans
la [spec](doc/specification.md#13-build-exécution-déploiement).

| Variable | Défaut | Rôle |
|---|---|---|
| `XMAS_ADDR` | `:8080` | adresse d'écoute |
| `XMAS_DB` | `./data/xmascount.db` | base SQLite |
| `XMAS_BASE_URL` | `http://localhost:8080` | URL publique |
| `XMAS_AUTH_MODE` | `oidc` | `oidc` ou `none` (dev) |
| `XMAS_OIDC_ISSUER` | — | `http://localhost:8081/realms/XMASCOUNT` |
| `XMAS_OIDC_CLIENT_ID` | — | `xmascount-web` |
| `XMAS_OIDC_CLIENT_SECRET` | — | secret du client |
| `XMAS_OIDC_ADMIN_ROLE` | `xmascount-admin` | rôle realm admin |
| `XMAS_SESSION_TTL` | `12h` | durée de session |

## Commandes

```bash
make help                 # liste toutes les cibles
make dev                  # Go + Vite
make dev-oidc             # Go + Vite + Keycloak
make server               # serveur Go seul
make web-dev              # Vite seul
make build                # front + binaire embarqué
make build-for-linux      # Linux amd64 (LINUX_ARCH=arm64 possible)
make build-for-linux-all  # Linux amd64 + arm64
make test                 # vet + tests Go + tests front + typecheck
make lint                 # golangci-lint
make keycloak-up          # Keycloak de dev
make docker-up            # stack complète
make db-reset             # supprime la base de dev
```

## Structure

```text
cmd/server/            point d'entrée Go
internal/config/       configuration
internal/auth/         Keycloak BFF, sessions, CSRF
internal/domain/       modèles et calcul du récapitulatif
internal/store/        SQLite et migrations
internal/httpapi/      API Gin
web/                   front Vue + embed.go
deploy/keycloak/       realm de développement
doc/specification.md   spécification complète
DECISIONS.md           journal des décisions d'architecture
```

## Tests

```bash
make test
```

- Domaine : parts, soldes, somme nulle, règlements, validation.
- Store : migrations, membres, sessions, dépenses, idées cadeaux, repas, rattachement Keycloak.
- HTTP : membres, cadeaux, frais, idées cadeaux, récapitulatif, repas, validation et permissions.
- Front : Vitest sur les helpers monétaires, la répartition, le tri, la recherche de membres et le filtrage des listes, `vue-tsc`, build Vite.
- CI : `.github/workflows/ci.yml` exécute Go et Web sur chaque push/PR.

## SQLite et sauvegarde

La base est un fichier SQLite (`XMAS_DB`, par défaut
`data/xmascount.db`). Elle est créée automatiquement et migrée au démarrage.
Pour sauvegarder : arrêter l'application puis copier le fichier, ou utiliser
`sqlite3 data/xmascount.db ".backup 'sauvegarde.db'"`. Avec Docker, le volume
`xmascount-data` contient `/data`.

## Sécurité

- Sessions HttpOnly côté serveur, aucun token dans le navigateur.
- PKCE S256 avec Keycloak, client confidentiel.
- Contrôle `Origin` sur les écritures.
- Aucun secret dans le dépôt ; `.env` est ignoré.
- `XMAS_AUTH_MODE=none` est strictement un mode de développement.
- Les identifiants Keycloak de développement (`alice`/`bob`, secret du client)
  ne doivent jamais être réutilisés en production.
- Politique de divulgation : [`SECURITY.md`](SECURITY.md).

## Contribuer

Les contributions sont bienvenues : voir [`CONTRIBUTING.md`](CONTRIBUTING.md) et
le [code de conduite](CODE_OF_CONDUCT.md). Pour une faille de sécurité,
utiliser le signalement privé décrit dans [`SECURITY.md`](SECURITY.md).

## Licence

Distribué sous licence [MIT](LICENSE). © 2026 Wolfx56.

Les polices embarquées (Inter, Cormorant Garamond) sont sous SIL OFL 1.1 ;
voir [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
