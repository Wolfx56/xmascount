# Politique de sécurité

Xmascount gère des dépenses, des parts et des sessions d'authentification.
Merci de signaler toute faille de manière responsable et **jamais dans une
issue publique**.

## Versions supportées

Les correctifs de sécurité sont appliqués sur `main` et sur la dernière
version publiée (tag ou image Docker).

## Signaler une vulnérabilité

Utilisez le **signalement privé GitHub** :

<https://github.com/Wolfx56/xmascount/security/advisories/new>

Merci d'inclure :

- une description du problème et de son impact ;
- les étapes de reproduction ou une preuve de concept ;
- la version ou le commit concerné ;
- votre environnement (binaire, Docker, `make dev`, mode `none` ou `oidc`).

N'ouvrez pas d'issue publique et ne publiez pas les détails avant qu'un
correctif ou un contournement ait été discuté.

## Périmètre

Sont particulièrement concernés :

- l'authentification OIDC, les sessions HttpOnly et le contrôle CSRF
  (`Origin`) ;
- les permissions (admin, dernier admin actif, archivage) ;
- le masquage des cadeaux et des idées cadeaux ;
- les invariants financiers (`Σ parts = montant`, `Σ soldes = 0`) ;
- les accès à la base SQLite et aux fichiers de sauvegarde.

## Hors périmètre

- Les identifiants de développement (`alice`/`bob`, `admin`/`admin`,
  `dev-xmascount-secret`) : ils sont publics et strictement réservés au
  développement local.
- `XMAS_AUTH_MODE=none` : mode de développement qui crée un administrateur
  implicite. L'utiliser en production est une erreur de configuration.
- Les rapports d'analyse automatique sans impact démontré.

## Engagement

Le projet est maintenu sur un temps bénévole : il n'y a pas de SLA, mais les
signalements sérieux sont traités en priorité et les crédits sont donnés dans
la mesure du possible.
