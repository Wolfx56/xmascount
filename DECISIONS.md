# Décisions d'architecture

Journal des choix structurants. La spécification fonctionnelle reste
[`doc/specification.md`](doc/specification.md).

## D1 — Une seule table `expenses` pour cadeaux et frais annexes

**Contexte** : cadeaux et frais partagent montant, payeur, participants et
parts. Deux tables imposeraient de dupliquer le moteur de répartition et de
réunir deux sources dans le récapitulatif.

**Décision** : `expenses.kind ∈ {gift, extra}`. Les champs spécifiques aux
cadeaux (`recipient_member_id`, `recipient_name`, `url`) sont nullable.

**Conséquence** : agrégats et récapitulatif triviaux ; les onglets filtrent par
`kind`.

## D2 — Montants en centimes entiers

**Décision** : stockage `INTEGER`, calculs `int64`. Aucun `float`. La conversion
en euros n'a lieu qu'à l'affichage.

**Conséquence** : pas d'erreur d'arrondi ; le reste de la division égale est
distribué centime par centime, de façon déterministe.

## D3 — Mono-année en v1

**Contexte** : un Noël par an, mais le multi-années ajoute des jointures et des
écrans de sélection.

**Décision** : pas de `year`/`season` en v1. Évolution documentée : table
`seasons`, `season_id` sur les dépenses et les jours de repas, migration des
données existantes.

## D4 — SQLite avec `modernc.org/sqlite`

**Décision** : SQLite, driver pur Go, `CGO_ENABLED=0`, binaire statique. WAL,
clés étrangères, `busy_timeout`. Une seule connexion ouverte, une seule
instance applicative.

**Pourquoi pas PostgreSQL** : une famille, un serveur, zéro dépendance
externe. Le volume et la concurrence sont triviaux.

**Limite** : pas de réplication ni de scaling horizontal.

## D5 — Authentification BFF avec sessions serveur

**Décision** : le serveur exécute le flow authorization code + PKCE contre
Keycloak et dépose un cookie opaque HttpOnly. Les tokens OIDC restent côté
serveur, les sessions vivent dans SQLite.

**Pourquoi** : évite d'exposer des tokens au JavaScript, permet une révocation
immédiate et simplifie le front. Le logout appelle l'end-session Keycloak.

## D6 — Realm `XMASCOUNT`, client `xmascount-web`

**Décision** : realm en majuscules `XMASCOUNT`, client confidentiel
`xmascount-web`, rôle realm `xmascount-admin`. Le realm de dev est importé par
`compose.yaml`.

**Dev** : identifiants `alice`/`alice` et `bob`/`bob`, secret
`dev-xmascount-secret`, redirects `:8080` et `:5173`. Non-production.

## D7 — shadcn-vue, style `vega`, base Reka UI

**Décision** : composants shadcn-vue générés dans `src/components/ui/`, Tailwind
CSS 4, thème par variables CSS. Le style visuel est personnalisé aux couleurs
de Noël, pas remplacé composant par composant.

**Conséquence** : les composants UI restent standards et faciles à régénérer ;
le thème vit dans `web/src/style.css`.

## D8 — Pas d'ORM

**Décision** : `database/sql`, requêtes paramétrées, migrations SQL embarquées.
Les calculs métier vivent dans `internal/domain` et sont testés sans base.

## D9 — Permissions de contenu partagé

**Décision** : tout membre authentifié peut créer, modifier et supprimer
cadeaux, frais et repas. Seul un admin gère la Famille.

**Pourquoi** : confiance familiale, friction minimale. Une évolution pourra
restreindre la suppression au créateur ou aux admins si nécessaire.

## D10 — Les repas ne portent pas de montants

**Décision** : l'onglet Repas gère uniquement l'organisation (jour, repas,
plat, membre, fait). Les achats vont dans Frais annexes.

**Pourquoi** : éviter deux sources de vérité financières. Un lien « ajouter aux
frais » pourra être ajouté plus tard.

## D11 — Règlement par heuristique gloutonne

**Décision** : apparier le plus gros débiteur au plus gros créancier jusqu'à
extinction, avec départage par identifiant. Au plus `n-1` virements.

**Pourquoi** : déterministe, explicable, suffisant pour une famille. Ce n'est
pas nécessairement le nombre minimal absolu de virements.

## D12 — Compose `full` et `host.docker.internal`

**Décision** : le profil `full` de Compose lance l'application dans un
conteneur et utilise `host.docker.internal:8081` pour joindre Keycloak.

**Limite** : sur Linux, le navigateur hôte doit résoudre ce nom ou l'on doit
utiliser un nom public. Le chemin recommandé en développement reste
`make keycloak-up` + `make dev-oidc` (application sur l'hôte).

## D13 — Règle de répartition égale et arrondis

**Décision** : la répartition égale calcule une base en centimes et distribue le
reste (0 à n−1 centimes) un centime par participant, dans l'ordre : payeur
d'abord s'il participe, puis identifiant croissant. La même règle est
implémentée dans `internal/domain/expense.go` et `web/src/lib/money.ts`, avec
des tests Go et Vitest.

**Conséquence** : le total est toujours exact ; l'aperçu front correspond au
calcul serveur.

## D14 — Lecture de tous les membres

**Décision** : `GET /api/v1/members` renvoie tous les membres, actifs et
archivés, à tout utilisateur authentifié. Les mutations restent réservées aux
admins.

**Pourquoi** : une dépense ancienne peut référencer un membre archivé ; sans
cette lecture, son nom et sa couleur seraient introuvables dans les listes et le
récapitulatif. Les formulaires filtrent les membres actifs.

## D15 — PATCH complet et endpoints `move`

**Décision** : les `PATCH` cadeaux/frais remplacent tous les champs éditables et
les parts. Les plats sont également remplacés en entier (`title`, `memberId`,
`note`, `done`), ce qui rend le toggle « fait » sans ambiguïté. Le
réordonnancement utilise des endpoints `/:id/move` avec une direction, et non
des positions brutes envoyées par le front.

**Pourquoi** : contrats simples, pas de patch partiel ambigu, réordonnancement
atomique côté SQLite.

## D16 — Tests front et CI

**Décision** : Vitest couvre les helpers monétaires et la répartition ;
`make test` exécute les tests front puis `vue-tsc`. GitHub Actions exécute Go
(vet, tests, lint) et Web (tests, typecheck, build) sur `main` et les PR.

**Pourquoi** : la parité front/back sur les centimes est critique et facile à
casser ; la CI rend la régression visible avant déploiement.

## D17 — Masquage des cadeaux

**Décision** : un cadeau peut être masqué à certains membres via la table
`expense_hidden_members` (liste noire). Le cadeau et son prix disparaissent de
l'onglet Cadeaux et du détail du récap pour ces membres. Les soldes, totaux et
règlements restent globaux et exacts.

**Règles** : un membre masqué ne peut être ni payeur ni participant, et
l'utilisateur qui édite ne peut pas se masquer lui-même. Le destinataire peut
être masqué (surprise). Aucun bypass administrateur. `GET /gifts` filtre par
viewer, `PATCH`/`DELETE` renvoient `404` si le cadeau est masqué, et le récap
expose `hasHiddenGifts`.

**Conséquence assumée** : la personne masquée voit des soldes globaux qui
incluent le cadeau, sans titre ni prix individuel. Cette règle protège
l'exactitude financière plutôt que de calculer un ledger différent par membre.

## D18 — Suppression du statut cadeau

**Décision** : les états `idea/bought/wrapped` sont supprimés du domaine, de
l'API, du front et de la base. La migration `0003_drop_gift_status.sql` exécute
`ALTER TABLE expenses DROP COLUMN status`.

**Pourquoi** : le suivi d'état n'est pas nécessaire ; un cadeau est simplement
une dépense partagée. La perte des anciennes valeurs de statut est acceptée.
