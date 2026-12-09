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

**Lisibilité** : le récapitulatif affiche la formule de chaque solde
(`payé − part attribuée = solde net`) et numérote les virements dans l'ordre
où l'algorithme les produit. Cette présentation explique les résultats sans
dupliquer ni modifier le calcul financier.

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

**Règles** : un membre explicitement masqué ne peut être ni payeur ni
participant, et l'utilisateur qui édite ne peut pas s'ajouter lui-même aux
masquages explicites. Le destinataire est masqué automatiquement s'il n'est pas
payeur ou participant ; un destinataire impliqué voit le cadeau, y compris s'il
l'achète pour lui-même. L'éditeur ne peut se choisir comme destinataire que
s'il est impliqué dans le financement. Aucun bypass administrateur.
`GET /gifts` filtre par viewer, `PATCH`/`DELETE` renvoient `404` si le cadeau
est masqué, et le récap expose `hasHiddenGifts`.

**Conséquence assumée** : la personne masquée voit des soldes globaux qui
incluent le cadeau, sans titre ni prix individuel. Cette règle protège
l'exactitude financière plutôt que de calculer un ledger différent par membre.

## D18 — Suppression du statut cadeau

**Décision** : les états `idea/bought/wrapped` sont supprimés du domaine, de
l'API, du front et de la base. La migration `0003_drop_gift_status.sql` exécute
`ALTER TABLE expenses DROP COLUMN status`.

**Pourquoi** : le suivi d'état n'est pas nécessaire ; un cadeau est simplement
une dépense partagée. La perte des anciennes valeurs de statut est acceptée.

## D19 — Idées cadeaux dans une table dédiée

**Contexte** : les idées glanées au fil de l'année n'ont ni prix, ni payeur, ni
parts. Les stocker dans `expenses` imposerait des montants nuls et les ferait
entrer dans le récapitulatif.

**Décision** : table `gift_ideas` séparée (`0004_gift_ideas.sql`), sans aucun
champ financier. Une idée peut viser un membre (`recipient_member_id`) ou un
destinataire libre (`recipient_name`). La visibilité est calculée directement :
une idée est masquée à son destinataire membre, sans table de masquage et sans
bypass administrateur. `GET /gift-ideas` filtre, `PATCH`/`DELETE` renvoient
`404` pour le destinataire.

**Transformation** : le bouton « Créer le cadeau » pré-remplit le formulaire de
dépense existant (titre, lien, destinataire) ; après création réussie du cadeau,
le front supprime l'idée. Le serveur ne relie pas les deux objets : une idée
supprimée ne peut pas être restaurée et aucun montant n'est inventé.

**Conséquence** : les idées ne modifient jamais les parts ni les soldes. La
table `expenses` reste la seule source financière.

## D20 — Tri et recherche de membres côté front

**Décision** : les listes de membres sont triées côté front avec
`Intl.Collator('fr', { sensitivity: 'base' })` et recherchées après
normalisation NFD (accents et casse ignorés). Les sélecteurs de payeur,
destinataire, participants, personnes masquées et responsable de plat utilisent
un combobox recherchable.

**Pourquoi** : `COLLATE NOCASE` de SQLite ne supprime pas les accents ; le tri
serveur reste `active DESC, name NOCASE` pour la stabilité, et le front applique
l'ordre français attendu (« Élodie » avec les E). La recherche doit accepter
« elodie » pour « Élodie ».

**Cadeaux** : la liste est triée par défaut par destinataire (ordre français,
sans destinataire en dernier), avec une bascule « Par payeur ». Le tri est
purement d'affichage et ne change pas l'ordre de l'API.

**Listes** : Cadeaux et Idées disposent d'un champ de recherche qui filtre la
liste déjà chargée par titre, notes, lien, destinataire et, selon l'onglet,
payeur ou auteur. Un sélecteur optionnel restreint la recherche à « Tout »
(défaut), « Titre », « Destinataire », puis « Payeur » ou « Auteur ». Le
filtrage réutilise `matchesQuery` et `normalizeText` ; aucun aller-retour
serveur supplémentaire.

## D21 — Payeurs partagés et destinataires multiples

**Décision** : une dépense peut être avancée par un payeur ou par deux payeurs.
Deux payeurs se partagent automatiquement le montant à 50/50 ; si le total en
centimes est impair, le centime restant revient au membre ayant l'identifiant
le plus petit. Les contributions enregistrées restent en centimes et leur
somme vaut exactement le montant.

**Destinataires** : un cadeau peut être destiné à plusieurs membres ou à un
nom libre unique. Chaque destinataire membre qui n'est pas financièrement
impliqué est masqué automatiquement. Un destinataire peut aussi payer ou
participer, notamment pour acheter un cadeau pour soi ; il voit alors le
cadeau. L'éditeur qui se choisit comme destinataire doit être impliqué pour ne
pas créer un cadeau qui lui serait immédiatement masqué. La migration 0005
ajoute les relations `expense_payers` et `expense_recipients` sans modifier les
migrations précédentes ; elle reprend les payeurs et destinataires déjà
enregistrés.
