# Contribuer à Xmascount

Merci de votre intérêt ! Ce projet est personnel mais les contributions
(rapports de bugs, correctifs, documentation) sont bienvenues. En participant,
vous acceptez le [code de conduite](CODE_OF_CONDUCT.md).

## Prérequis

- Go 1.26+
- Node 24 (ou 22.12+) et pnpm 10+
- Docker, uniquement pour le parcours Keycloak

## Installation

```bash
make env      # crée .env depuis .env.example
make deps     # dépendances Go + front
make dev      # Go :8080 + Vite :5173, sans Keycloak
```

Pour tester l'authentification réelle :

```bash
make keycloak-up
make dev-oidc
```

Les comptes `alice`/`bob` et le secret du client Keycloak sont réservés au
développement local.

## Tests

```bash
make test     # go vet + tests Go + Vitest + vue-tsc
make lint     # golangci-lint
make build    # binaire avec le front embarqué
```

`make test` doit passer avant toute pull request. La CI exécute les mêmes
vérifications, plus `make lint`.

## Conventions

- **Montants** : centimes entiers (`int64`), jamais de `float`. La conversion
  en euros n'a lieu qu'à l'affichage.
- **Répartition** : préserver `Σ parts = montant` et `Σ soldes = 0` ; ajouter
  un test pour tout nouveau cas financier.
- **Base** : SQLite uniquement, pas d'ORM. Toute migration est additive
  (`000N_*.sql`), ne jamais modifier une migration déjà appliquée.
- **Go** : `gofmt`, `go vet`, erreurs de store sentinelles, écritures
  multi-tables en transaction.
- **Front** : `<script setup lang="ts">`, TypeScript strict, mobile-first,
  accessibilité (labels, focus visible, contrastes AA).
- **Langues** : libellés de l'interface en français, code et commentaires en
  anglais.
- **Documentation** : mettre à jour `README.md`, `doc/specification.md` et
  `DECISIONS.md` si le comportement change.
- **Données personnelles** : aucun nom, montant, export de base ou capture
  réelle dans les tests, la documentation ou les issues.

## Pull requests

1. Une PR par sujet, avec un titre clair.
2. Décrire le problème, la solution et les tests ajoutés.
3. Cocher la checklist du template de PR.
4. Les commits suivent le style `type: description` (`feat:`, `fix:`,
   `docs:`, `test:`, `ci:`, `chore:`).

Pour les failles de sécurité, ne pas ouvrir de PR publique : voir
[`SECURITY.md`](SECURITY.md).
