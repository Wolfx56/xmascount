# Xmascount

Le tricount des cadeaux et des repas de Noël en famille.

Xmascount remplace le tableur de fin d'année : cadeaux, frais annexes,
répartition des dépenses, remboursements et planning des repas, dans une
interface aux couleurs de Noël.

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

Prérequis : Go 1.26+, Node 22+, pnpm, Docker (optionnel, pour Keycloak).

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

## Conversion des comptes de foyer

Le script `scripts/ops/split_household_members.py` convertit les anciens
comptes `IsaPat`, `Flore & Florent` et `Solène & Nathan` en membres individuels.
Il partage payeurs et parts des cadeaux et frais annexes à 50/50, développe
destinataires et masquages, puis archive les comptes de foyer. Le mode par
défaut est un dry-run non destructif :

```bash
python3 scripts/ops/split_household_members.py /chemin/vers/xmascount.db
```

Pour appliquer, arrêter l'application et ajouter `--apply`. Le script crée
d'abord une sauvegarde cohérente SQLite à côté de la base, puis vérifie les
sommes des contributions, parts et soldes avant de valider la transaction :

```bash
python3 scripts/ops/split_household_members.py /chemin/vers/xmascount.db --apply
```

## Sécurité

- Sessions HttpOnly côté serveur, aucun token dans le navigateur.
- PKCE S256 avec Keycloak, client confidentiel.
- Contrôle `Origin` sur les écritures.
- Aucun secret dans le dépôt ; `.env` est ignoré.
- `XMAS_AUTH_MODE=none` est strictement un mode de développement.

## Licence

Projet privé familial. Ajouter une licence explicite si le dépôt est publié.
