# AGENTS.md

Guide des agents IA travaillant dans ce dépôt.

## Statut du projet

Xmascount est une application familiale de gestion des cadeaux et repas de
Noël. Les lots M0–M9 sont en place : serveur Gin, front Vue embarqué, SQLite,
authentification Keycloak BFF, CRUD Famille, Cadeaux, Idées cadeaux, Frais
annexes, Récapitulatif et Repas. Les montants sont en centimes, la répartition
est calculée côté serveur et vérifiée par des tests Go et Vitest.

Les prochains chantiers sont les évolutions du §16 de la spec (multi-années,
export, notifications), pas des fonctionnalités manquantes de la v1.

**Source de vérité : [`doc/specification.md`](doc/specification.md).** Lire les
sections concernées avant toute implémentation. Toute déviation doit être
consignée dans [`DECISIONS.md`](DECISIONS.md).

## Règles dures

- **Périmètre mono-année** : pas de colonne `year`/`season` en v1. Le
  multi-années est une évolution documentée, pas une initiative.
- **Monnaie** : tout est en **centimes entiers**. Jamais de `float`, jamais de
  division monétaire en front. L'affichage seul convertit en euros.
- **Invariants** : `Σ shares = amount_cents` et `Σ soldes = 0`. Toute nouvelle
  fonctionnalité financière doit les préserver et être testée.
- **SQLite uniquement**, via `modernc.org/sqlite`, pas d'ORM, pas de PostgreSQL.
  Une seule instance applicative ; WAL + `busy_timeout`.
- **Migrations additives** : ne jamais modifier une migration déjà appliquée.
  Ajouter `0006_*.sql` (les migrations 0001–0005 existent).
- **Masquage des cadeaux** : liste noire `expense_hidden_members` et
  destinataires dans `expense_recipients`, uniquement pour `kind='gift'`. Les
  destinataires sont masqués automatiquement sauf s'ils sont payeur ou
  participant (achat pour soi permis). L'éditeur qui se choisit comme
  destinataire doit aussi être impliqué afin de ne pas se masquer lui-même.
  Un membre explicitement masqué ne peut être ni payeur ni participant ; aucun
  bypass admin. Les soldes, totaux et règlements du récap restent globaux, seul
  le détail visible est filtré.
- **Comptes communs** : une dépense peut avoir un ou deux payeurs. Deux payeurs
  avancent chacun exactement la moitié, avec le centime impair au plus petit
  identifiant ; le domaine conserve les contributions en centimes et vérifie
  que `Σ contributions payées = amount_cents`.
- **Statut cadeau supprimé** : ne pas réintroduire `idea/bought/wrapped` ni la
  colonne `status` (migration 0003).
- **Auth** : session HttpOnly côté serveur (BFF). Aucun token OIDC dans le
  navigateur. Toute écriture passe par le contrôle CSRF `Origin`.
- **Permissions** : tout membre connecté gère le contenu partagé ; seul un
  admin gère la Famille. Toujours conserver au moins un admin actif.
- **Aucun secret commité** : variables d'environnement uniquement. Les
  identifiants du realm de dev sont explicitement non-production.
- **Ne pas casser le build** : `make test` doit passer avant de considérer une
  tâche terminée.

## Stack

- Go 1.26, Gin 1.12, `modernc.org/sqlite`, `coreos/go-oidc/v3`,
  `golang.org/x/oauth2`.
- Vue 3.5, Vite 8, TypeScript strict, Pinia, vue-router, Tailwind CSS 4,
  shadcn-vue (style `vega`, base Reka UI), `@lucide/vue`, `vue-sonner`, Vitest.
- Front statique embarqué dans le binaire via `//go:embed all:dist`.
- Keycloak : realm `XMASCOUNT`, client confidentiel `xmascount-web`.

## Commandes

```bash
make dev                  # Go (:8080) + Vite (:5173), auth none
make dev-oidc             # idem, avec Keycloak
make server               # serveur Go seul
make web-dev              # Vite seul
make run                  # build complet + binaire embarqué (:8080)
make build                # front + bin/xmascount
make build-for-linux      # Linux (LINUX_ARCH=amd64 par défaut)
make build-for-linux-all  # Linux amd64 + arm64
make test                 # go vet + tests Go + tests front + vue-tsc
make test-go
make test-web
make lint                 # golangci-lint
make keycloak-up          # Keycloak de dev (:8081)
make docker-up            # stack complète (profil full)
make db-reset             # supprime la base de dev (confirmation)
```

Chargement de l'environnement : les cibles Make sourcent `.env` (créé depuis
`.env.example`). Le binaire ne lit pas `.env` lui-même.

## Architecture

```text
cmd/server/         main, flags, démarrage/arrêt
internal/config/    env -> Config typée, validation
internal/auth/      OIDC discovery, PKCE, sessions, CSRF, middleware
internal/domain/    modèles + répartition + ComputeRecap (pur, testé)
internal/store/     SQLite, migrations, requêtes membres/sessions/dépenses/repas
internal/httpapi/   Gin, handlers, DTO, validation, erreurs
  expenses.go       cadeaux + frais annexes
  recap.go          soldes et règlements
  meals.go          jours, repas et plats
internal/version/   version injectée
web/                front Vue + embed.go + handler.go SPA
  src/components/expenses/  formulaire et carte de dépense
  src/components/meals/     formulaire jour/repas/plat
deploy/keycloak/    realm de dev
.github/workflows/  CI Go + Web
```

Flux d'une requête : Gin → middlewares (logs, sécurité, CSRF) → auth
(cookie/session) → handler → store → SQLite. Le front appelle `/api/v1/*` avec
`credentials: same-origin`.

## Conventions Go

- `gofmt` obligatoire. `go vet ./...` avant tout commit.
- Pas d'ORM : `database/sql`, requêtes paramétrées.
- Les écritures multi-tables passent par une transaction.
- Les services et le domaine restent testables sans HTTP ; les handlers ne
  contiennent pas de calcul métier complexe.
- Erreurs de store sentinelles (`ErrNotFound`, `ErrEmailExists`,
  `ErrLastAdmin`, `ErrInactive`, `ErrInvalidShares`) et mapping centralisé dans
  `internal/httpapi/errors.go`.
- DTO JSON : `camelCase`, montants suffixés `Cents`, dates ISO 8601.
- Toute lecture de membres renvoie la liste complète (actifs + archivés) pour
  résoudre les noms des anciennes dépenses ; les formulaires filtrent sur
  `active`.
- Les `PATCH` de cadeaux/frais remplacent tous les champs éditables et les
  parts ; le serveur recalcule ou valide la répartition puis vérifie
  `Σ parts = montant`.
- Le réordonnancement des repas passe par les endpoints `/:id/move` avec
  `{direction:"up"|"down"}` ; ne pas exposer de position brute au front.
- Logs structurés `slog`, jamais de secret ni de token.

## Conventions front

- `<script setup lang="ts">`, Composition API, TypeScript strict.
- Les composants shadcn-vue dans `src/components/ui/` sont générés : ne pas les
  modifier sans raison. Le thème passe par les variables CSS de
  `src/style.css`.
- Les composants métier vivent dans `src/views/` et
  `src/components/{layout,common,expenses,meals}/`.
- Les helpers monétaires (`parseEuroToCents`, `splitEqually`) vivent dans
  `src/lib/money.ts` et doivent rester alignés sur `internal/domain/expense.go`.
  Toute modification de la règle de reste doit mettre à jour les deux tests.
- Client API typé dans `src/lib/api.ts` ; types partagés dans
  `src/lib/types.ts`.
- Toute nouvelle route front doit être ajoutée à `src/router.ts` et à la
  navigation de `AppShell.vue` si elle est visible.
- Libellés UI en **français**, code et commentaires en anglais.
- Accessibilité : labels, focus visible, navigation clavier, contrastes AA.
- Mobile-first : tester à 375 px de large.
- Le doré ne doit pas servir de couleur de texte courant sur fond crème.

## Auth et sécurité

- Le navigateur ne reçoit qu'un cookie `xmascount_session`.
- `GET /api/v1/me` renvoie le membre et `isAdmin`.
- Le middleware recharge le membre à chaque requête : une promotion ou un
  archivage prend effet immédiatement.
- Les routes admin utilisent `requireAdmin()` ; ne jamais se fier au front.
- En mode `none`, un membre « Dev » admin est créé automatiquement. C'est un
  mode développement uniquement.

## Definition of done

1. `make test` vert (vet, tests Go, tests front, `vue-tsc`).
2. `make build` produit `bin/xmascount` et le binaire sert le front.
3. Les nouveaux cas métier sont couverts par des tests (domaine et/ou store et/ou
   HTTP).
4. `doc/specification.md` et `README.md` sont à jour si le comportement change.
5. Pas de secret, pas de `web/dist` commité, pas de base `.db` commitée.
6. Le parcours manuel `make dev` fonctionne (ou `make dev-oidc` si l'auth est
   concernée).

## Ajouter une fonctionnalité — checklist

1. Mettre à jour la spec (section onglet, API, règles métier).
2. Si le schéma change : nouvelle migration `000N_*.sql`, jamais modifier
   l'ancienne.
3. Ajouter les modèles/business rules dans `internal/domain` + tests.
4. Ajouter les requêtes dans `internal/store` + tests.
5. Ajouter les handlers dans `internal/httpapi` + tests, avec validation et
   permissions.
6. Ajouter les types et méthodes dans `web/src/lib/api.ts`.
7. Construire la vue et les composants ; mettre à jour le routeur/nav.
8. Vérifier le rendu mobile, le mode sombre et les états vide/erreur/chargement.
9. Mettre à jour README/spec et lancer `make test` + `make build`.

## Limites connues

- Mono-année : un seul Noël, pas d'historique.
- Une seule instance : SQLite et processus unique.
- Les repas n'ont pas de montant ; les achats vont dans les frais annexes.
- L'heuristique de règlement est simple, pas mathématiquement minimale.
- Les identifiants Keycloak de dev (`alice`/`bob`, secret du client) ne doivent
  jamais être réutilisés en production.
