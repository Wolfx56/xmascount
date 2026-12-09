# Spécification — Xmascount

> Source de vérité du projet. Toute déviation doit être documentée dans
> `DECISIONS.md`. Dernière mise à jour : décembre 2026.

## 1. Contexte et objectif

Xmascount est une application web familiale auto-hébergée qui remplace un
tableur ou un tricount généraliste pour organiser un Noël :

- lister les **cadeaux**, leur prix, leur payeur, leur destinataire et les
  personnes qui participent au financement ;
- enregistrer les **frais annexes** (décoration, transport, boissons…) ;
- calculer un **récapitulatif** fiable : qui a payé quoi, qui doit combien et à
  qui rembourser ;
- planifier les **repas** : qui prépare quoi, par jour et par repas ;
- administrer les **membres de la famille**.

L'application est conçue pour une seule famille, sur une seule instance, à
l'échelle de quelques dizaines de personnes et de quelques centaines de
dépenses par Noël.

## 2. Objectifs et non-objectifs

### Objectifs

- Saisie rapide sur mobile pendant les courses ou en cuisine.
- Calculs monétaires exacts, sans erreur d'arrondi.
- Interface en français, aux couleurs de Noël (rouge, doré, vert sapin).
- Authentification déléguée à Keycloak, sans token exposé au navigateur.
- Déploiement simple : un binaire Go, un fichier SQLite, une image Docker.
- Données privées, aucun service tiers, aucune télémétrie.

### Non-objectifs v1

- Multi-années / historique de plusieurs Noëls (voir §16).
- Comptabilité multi-devises : tout est en euros.
- Gestion de plusieurs familles ou multi-tenant.
- Application mobile native.
- Notifications push ou e-mail.
- Import/export comptable.

## 3. Rôles et permissions

| Rôle | Attribution | Droits |
|---|---|---|
| `member` | membre rattaché à un compte Keycloak | lire tout le contenu partagé, créer/modifier/supprimer cadeaux, frais et repas |
| `admin` | rôle applicatif ou rôle realm `xmascount-admin` | tout ce qui précède + CRUD des membres, promotion/rétrogradation, archivage |

- Le **premier membre créé** devient automatiquement administrateur.
- Un rôle Keycloak `xmascount-admin` **promeut** un membre, mais ne le
  rétrograde jamais automatiquement (évite un verrouillage par mauvaise
  configuration du realm).
- Un administrateur peut changer le rôle d'un membre dans l'onglet Famille.
- Il doit toujours rester **au moins un administrateur actif**.
- Un membre archivé ne peut plus se connecter. Son historique financier reste
  conservé et visible dans le récapitulatif.

## 4. Vocabulaire

- **Membre** : personne de la famille, avec un nom, une couleur et un compte
  Keycloak facultatif.
- **Dépense** : mouvement financier de type `gift` (cadeau) ou `extra` (frais
  annexe). Elle possède un montant, un payeur et des parts par participant.
- **Payeur** : membre qui a avancé l'argent.
- **Part** : somme due par un participant pour une dépense.
- **Solde** : `payé − dû`. Positif = créancier, négatif = débiteur.
- **Règlement** : virement proposé entre un débiteur et un créancier.

## 5. Règles métier

### 5.1 Montants

- Tous les montants sont stockés et calculés en **centimes entiers**
  (`INTEGER` SQLite, `int64` Go). Aucun `float` dans le domaine.
- L'API expose `amountCents`, `shareCents`, `paidCents`, `owedCents`,
  `balanceCents`.
- L'affichage utilise `Intl.NumberFormat('fr-FR', { currency: 'EUR' })`.

### 5.2 Répartition d'une dépense

Le client choisit :

- `split.mode = "equal"` avec la liste des participants : le serveur calcule
  les parts égales ; le reste de la division est distribué **1 centime par
  participant**, en commençant par le payeur s'il participe, puis par ordre
  croissant d'identifiant ;
- `split.mode = "custom"` avec une part explicite par participant.

Invariant : la somme des parts est **exactement égale** au montant de la
dépense. Le serveur refuse toute autre valeur (`400`).

Une dépense est avancée par un payeur ou, pour un compte commun, par deux
payeurs. Dans ce dernier cas, le montant payé est automatiquement réparti à
50/50 entre eux, indépendamment des participants qui supportent le coût. Si le
montant contient un centime impair, celui-ci est attribué au membre ayant le
plus petit identifiant. La somme des contributions payées reste exactement
égale au montant de la dépense.

### 5.3 Récapitulatif

Pour chaque membre :

```
payé  = Σ contributions avancées par le membre
dû    = Σ parts des dépenses auxquelles il participe
solde = payé − dû
```

Invariant global : `Σ soldes = 0`.

Les règlements sont calculés par une heuristique gloutonne : le plus gros
débiteur paie le plus gros créancier, jusqu'à extinction. Elle produit au plus
`n − 1` virements, reste déterministe (départage par identifiant) et est
suffisamment simple à expliquer à la famille. Elle n'est pas garantie
mathématiquement minimale au sens absolu.

Le récapitulatif explicite le calcul individuel (`payé − part attribuée =
solde`) et présente les virements dans l'ordre des étapes gloutonnes. Chaque
étape associe le débiteur au solde le plus négatif au créancier au solde le plus
positif ; on poursuit quand l'un des deux est soldé.

### 5.4 Suppression et archivage

- Un membre référencé par une dépense ne peut pas être supprimé : il est
  **archivé** (`active = 0`).
- L'archivage est réversible.
- Impossible d'archiver ou de rétrograder le dernier administrateur actif
  (`409`).
- Le dernier administrateur ne peut pas s'auto-archiver.

### 5.5 Mono-année

La v1 gère **un seul Noël à la fois**. Aucune table ni colonne `year`/`season`
n'existe. Un futur lot ajoutera une table `seasons` et des clés étrangères,
avec migration des données existantes vers une saison initiale.

## 6. Fonctionnalités par onglet

### 6.1 Cadeaux `/cadeaux`

- Liste des cadeaux : titre, un ou plusieurs destinataires, prix, un ou deux
  payeurs et participants.
- Confidentialité : un cadeau peut être masqué à certains membres. Le cadeau,
  son prix et son détail disparaissent alors pour eux.
- Tout destinataire membre est automatiquement masqué du cadeau (cadeau
  surprise). D'autres membres peuvent également être masqués. Les payeurs, les
  participants et l'utilisateur qui édite voient toujours le cadeau.
- Aucun bypass administrateur : un admin masqué ne voit pas le cadeau.
- Création/édition : titre, description, lien, prix, un ou deux payeurs, un ou
  plusieurs destinataires membres (ou un destinataire en texte libre),
  participants, répartition égale ou personnalisée, liste des personnes
  masquées.
- Aperçu live de la part de chaque participant avant validation.
- Suppression avec confirmation.
- Total des cadeaux et part moyenne.
- Tri de la liste par destinataire (par défaut, ordre alphabétique français) ou
  par payeur.
- Recherche dans la liste par titre, notes, lien, destinataire ou payeur,
  insensible aux accents et à la casse. Un sélecteur optionnel restreint la
  recherche à **Tout** (défaut), **Titre**, **Destinataire** ou **Payeur**.
- Les sélecteurs de membres (payeur, destinataire, participants, personnes
  masquées) sont recherchables par prénom.

**Critères d'acceptation**

- La somme des parts affichée est toujours égale au prix.
- Un cadeau peut être offert par un seul membre (payeur non participant).
- Deux payeurs partagent automatiquement le montant à 50/50 ; le récap crédite
  chacun de sa contribution réelle et conserve `Σ soldes = 0`.
- En cas de centime impair, le membre avec l'identifiant le plus petit reçoit
  le centime restant.
- Plusieurs membres peuvent être destinataires d'un cadeau ; chacun ne voit ni
  le cadeau ni son prix, sauf s'il en est aussi payeur ou participant. Il est
  donc possible d'acheter un cadeau pour soi. L'éditeur qui se choisit comme
  destinataire doit aussi payer ou participer, sinon le cadeau lui serait
  immédiatement masqué.
- Les anciens cadeaux où le destinataire était déjà payeur ou participant
  restent visibles pour cette personne ; ce comportement s'applique aussi aux
  nouveaux cadeaux.
- Le destinataire peut être extérieur à la famille (ex. « Mamie »).
- Une personne masquée ne voit ni le cadeau ni son prix dans l'onglet Cadeaux.
  Elle ne peut pas être payeur ni participante, pour que ses soldes restent
  exacts.
- Un cadeau masqué n'apparaît pas dans le détail du récap de la personne
  concernée, mais les soldes et règlements restent globaux.

### 6.2 Idées cadeaux `/idees`

- Liste d'idées glanées au fil de l'année : titre obligatoire, lien, notes,
  destinataire facultatif (membre ou texte libre).
- Une idée ne porte ni montant, ni payeur, ni parts : elle n'entre jamais dans
  le récapitulatif.
- Une idée associée à un membre est **invisible pour ce destinataire**, pour
  préserver la surprise. Aucun bypass administrateur.
- Action « Créer le cadeau » : ouvre le formulaire Cadeaux pré-rempli avec le
  titre, le lien et le destinataire ; le cadeau enregistré remplace l'idée, qui
  est alors supprimée de la liste.
- Ajout, édition et suppression avec confirmation.
- Recherche dans la liste par titre, notes, lien, destinataire ou auteur,
  insensible aux accents et à la casse. Un sélecteur optionnel restreint la
  recherche à **Tout** (défaut), **Titre**, **Destinataire** ou **Auteur**.

**Critères d'acceptation**

- Une idée sans destinataire est visible par tous.
- Une idée destinée à un membre n'apparaît ni dans sa liste, ni dans un accès
  direct (`PATCH`/`DELETE` renvoient `404`).
- La transformation en cadeau demande le prix, le payeur et la répartition ;
  l'idée n'est supprimée qu'après la création réussie du cadeau.
- Les idées ne modifient ni les parts ni les soldes.

### 6.3 Frais annexes `/frais`

- Même moteur de dépense, avec catégorie : `deco`, `transport`, `drinks`,
  `packaging`, `other`, et une date. Comme pour les cadeaux, un ou deux membres
  peuvent payer ; deux payeurs partagent automatiquement la somme à 50/50.
- Liste filtrable par catégorie, total cumulé.
- Ajout/édition/suppression.

**Critères d'acceptation**

- Un frais annexe apparaît immédiatement dans le récapitulatif.
- Le payeur et les participants sont visibles dans la liste.

### 6.4 Récapitulatif `/recap`

- Cartes par membre : formule `total payé − part attribuée = solde net`, puis
  indication claire du montant à recevoir, à payer ou du compte équilibré.
- Créanciers en vert/doré, débiteurs en rouge.
- Liste numérotée des règlements, dans l'ordre glouton : « Alice doit 12,50 €
  à Bob », avec une explication concise de l'étape.
- Tableau détaillé de toutes les dépenses visibles.
- Si des cadeaux sont masqués au lecteur, le détail les omet et une note
  explique que les soldes, totaux et règlements restent globaux.
- Alerte si l'invariant de somme nulle est violé (ne doit pas arriver).
- État vide explicite si aucune dépense.

**Critères d'acceptation**

- La somme des soldes affichés vaut zéro.
- Les montants sont formatés en euros français.
- Un membre archivé avec un solde non nul reste visible.

### 6.5 Repas `/repas`

Hiérarchie à trois niveaux :

1. **Jour** : libellé et date facultative (ex. « Mardi 24 décembre »).
2. **Repas** : libellé et heure facultative (ex. « Dîner », 20:00).
3. **Plat** : intitulé, membre assigné facultatif, note, case « fait ».

- Ajout/édition/suppression aux trois niveaux.
- Réordonnancement par boutons monter/descendre.
- Aucun montant dans cet onglet : les achats vont dans les frais annexes.
- Un plat peut être assigné à un membre archivé ? Non : seuls les membres
  actifs sont proposés, mais un plat existant conserve son assignation.

**Critères d'acceptation**

- Supprimer un jour supprime ses repas et plats (cascade).
- Les sections sont ordonnées par position, puis par date.
- La case « fait » est persistée.

### 6.6 Famille `/famille` (admin)

- Tableau : nom, email, rôle, statut, liaison Keycloak, couleur.
- Tri alphabétique français, insensible aux accents, membres actifs d'abord.
- Recherche par prénom ou email, insensible aux accents et à la casse.
- Ajout, édition, archivage, réactivation.
- Couleurs issues d'une palette de Noël.
- Email facultatif, unique, insensible à la casse.
- Un membre invité par email est rattaché à son compte Keycloak à sa première
  connexion.

**Critères d'acceptation**

- Les actions sont refusées aux non-admins (`403`).
- Le dernier admin ne peut pas être retiré.
- Un membre avec des dépenses ne peut pas être supprimé définitivement.

## 7. Modèle de données

```text
members
  id, keycloak_sub (unique), email (unique, nocase), name, color,
  role (admin|member), active, created_at

sessions
  id_hash (pk), member_id → members, subject, username, name, email,
  created_at, expires_at

expenses
  id, kind (gift|extra), title, amount_cents, payer_id → members (principal),
  spent_on, category, notes,
  recipient_member_id → members (legacy/primary), recipient_name, url,
  created_at, updated_at

expense_payers
  expense_id → expenses (cascade), member_id → members, paid_cents,
  PRIMARY KEY (expense_id, member_id)

expense_shares
  expense_id → expenses (cascade), member_id → members,
  share_cents, PRIMARY KEY (expense_id, member_id)

expense_recipients
  expense_id → expenses (cascade), member_id → members,
  PRIMARY KEY (expense_id, member_id)

expense_hidden_members
  expense_id → expenses (cascade), member_id → members,
  PRIMARY KEY (expense_id, member_id)

gift_ideas
  id, title, url, notes,
  recipient_member_id → members (nullable), recipient_name,
  created_by_member_id → members, created_at, updated_at

meal_days
  id, date, label, position

meals
  id, day_id → meal_days (cascade), label, time, position

meal_items
  id, meal_id → meals (cascade), title, member_id → members,
  note, done, position
```

### Pourquoi une seule table `expenses` ?

Cadeaux et frais annexes partagent exactement le même mécanisme financier
(montant, contributions des payeurs, parts). Une seule table garantit que le
récapitulatif ne peut pas oublier une catégorie et simplifie les agrégats. Les
champs spécifiques aux cadeaux (`recipient_*`, `url`) sont nullable pour les
frais.

`expense_payers` enregistre les contributions payées en centimes. Une migration
reprend l'ancien `payer_id` pour chaque dépense ; `payer_id` reste l'identifiant
principal pour compatibilité. `expense_recipients` conserve le ou les membres
destinataires et est initialisée depuis l'ancien `recipient_member_id`.

`expense_hidden_members` est une liste de masquages supplémentaires.
`expense_recipients` masque automatiquement les destinataires membres qui ne
sont ni payeurs ni participants. Un destinataire impliqué dans le financement
voit le cadeau, ce qui permet notamment de l'acheter pour soi. L'utilisateur
qui édite ne peut pas enregistrer un cadeau qui lui serait masqué. Ces règles
ne concernent que les cadeaux. Le
statut de cadeau (`idea/bought/wrapped`) a été supprimé par la migration
`0003_drop_gift_status.sql` et ne fait plus partie du modèle.

`gift_ideas` est volontairement séparée de `expenses` : une idée n'a pas de
montant et ne doit jamais entrer dans les parts ni dans le récapitulatif. Elle
devient une dépense uniquement lors de sa transformation en cadeau. La
visibilité d'une idée est calculée directement depuis `recipient_member_id` :
aucune table de masquage supplémentaire.

## 8. Persistance — SQLite

- **SGBD** : SQLite 3, fichier unique.
- **Driver** : `modernc.org/sqlite` (pur Go, `CGO_ENABLED=0`, binaire statique).
- **Fichier** : variable `XMAS_DB`, défaut `./data/xmascount.db`. Le répertoire
  est créé automatiquement.
- **Pragmas** : `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`,
  `synchronous=NORMAL`.
- **Accès** : `database/sql`, requêtes préparées, pas d'ORM. Une seule
  connexion ouverte (`SetMaxOpenConns(1)`) pour cette application familiale ;
  WAL permet malgré tout des lectures concurrentes.
- **Migrations** : fichiers SQL embarqués dans `internal/store/migrations/`,
  appliqués au démarrage dans une transaction, suivis par `schema_migrations`.
  Une migration appliquée ne doit jamais être modifiée ; on en ajoute une
  nouvelle.
- **Sauvegarde** : arrêter l'application puis copier le fichier `.db` (et, si
  présente, `-wal`) ; ou `sqlite3 data/xmascount.db ".backup 'sauvegarde.db'"`.
  Le volume Docker `xmascount-data` contient la base.
- **Limites** : une seule instance applicative, pas de réplication, pas de
  scaling horizontal. Adapté à une famille, pas à un SaaS.

## 9. API REST

Préfixe `/api/v1`. JSON uniquement. Authentification par session HttpOnly.

### Endpoints

| Méthode | Route | Accès | Description |
|---|---|---|---|
| GET | `/healthz` | public | liveness |
| GET | `/auth/login?redirect=` | public | démarre le flow OIDC |
| GET | `/auth/callback` | public | retour Keycloak |
| POST | `/auth/logout` | session | détruit la session, renvoie `{redirect}` |
| GET | `/api/v1/me` | session | membre courant + `isAdmin` |
| GET | `/api/v1/members` | session | tous les membres (actifs et archivés), pour résoudre les noms |
| POST | `/api/v1/members` | admin | crée un membre |
| PATCH | `/api/v1/members/:id` | admin | modifie nom, email, couleur, rôle, actif |
| DELETE | `/api/v1/members/:id` | admin | archive le membre |
| GET | `/api/v1/gifts` | session | liste des cadeaux visibles pour le lecteur |
| POST | `/api/v1/gifts` | session | crée un cadeau |
| PATCH | `/api/v1/gifts/:id` | session | remplace le cadeau, ses parts et sa visibilité |
| DELETE | `/api/v1/gifts/:id` | session | supprime un cadeau |
| GET | `/api/v1/gift-ideas` | session | liste des idées visibles pour le lecteur |
| POST | `/api/v1/gift-ideas` | session | crée une idée cadeau |
| PATCH | `/api/v1/gift-ideas/:id` | session | remplace le titre, le lien, les notes et le destinataire |
| DELETE | `/api/v1/gift-ideas/:id` | session | supprime une idée |
| GET | `/api/v1/expenses?category=` | session | liste des frais annexes, filtre optionnel |
| POST | `/api/v1/expenses` | session | crée un frais annexe |
| PATCH | `/api/v1/expenses/:id` | session | remplace le frais et ses parts |
| DELETE | `/api/v1/expenses/:id` | session | supprime un frais |
| GET | `/api/v1/recap` | session | membres, soldes, règlements, détail visible, totaux et `hasHiddenGifts` |
| GET | `/api/v1/meal-days` | session | arbre complet des repas |
| POST | `/api/v1/meal-days` | session | crée un jour |
| PATCH/DELETE | `/api/v1/meal-days/:id` | session | édite / supprime un jour |
| PATCH | `/api/v1/meal-days/:id/move` | session | réordonne un jour (`{direction:"up"|"down"}`) |
| POST | `/api/v1/meal-days/:id/meals` | session | crée un repas |
| PATCH/DELETE | `/api/v1/meals/:id` | session | édite / supprime un repas |
| PATCH | `/api/v1/meals/:id/move` | session | réordonne un repas |
| POST | `/api/v1/meals/:id/items` | session | crée un plat |
| PATCH/DELETE | `/api/v1/meal-items/:id` | session | remplace / supprime un plat (`title`, `memberId`, `note`, `done`) |
| PATCH | `/api/v1/meal-items/:id/move` | session | réordonne un plat |

Notes de contrat :

- `PATCH /gifts/:id` et `PATCH /expenses/:id` remplacent **tous** les champs
  éditables et la répartition. Le cadeau remplace aussi sa liste
  `hiddenFromMemberIds`.
- Un cadeau masqué pour l'utilisateur courant est invisible : `PATCH` et
  `DELETE` renvoient `404`, comme s'il n'existait pas.
- `payerIds` contient un ou deux membres ; deux payeurs contribuent à parts
  égales. `payerId` reste l'identifiant du payeur principal pour compatibilité
  et pour départager les centimes des parts égales.
- `recipientMemberIds` contient tous les destinataires membres. Le champ
  historique `recipientMemberId` continue d'indiquer le premier destinataire.
- Les membres de `recipientMemberIds` sont masqués automatiquement, sans
  bypass administrateur, sauf s'ils sont payeurs ou participants. L'éditeur ne
  peut se choisir comme destinataire que s'il participe au financement.
- `hiddenFromMemberIds` permet de masquer le cadeau à d'autres membres. Les
  payeurs, les participants et l'utilisateur qui édite ne peuvent pas être
  masqués par cette liste.
- Aucun bypass administrateur : la règle de visibilité s'applique à tous.
- `GET /gift-ideas` omet les idées dont le lecteur est le destinataire.
  `PATCH` et `DELETE` sur une idée masquée renvoient `404`. Une idée portant à
  la fois `recipientMemberId` et `recipientName` est refusée.
- `GET /recap` calcule les soldes et totaux sur toutes les dépenses, mais
  filtre le détail `expenses` pour le lecteur. `hasHiddenGifts` signale qu'un
  cadeau au moins est masqué.
- `PATCH /meals/:id` remplace le libellé et l'heure.
- `PATCH /meal-items/:id` remplace le titre, le membre assigné, la note et
  l'état `done` ; c'est ce que le front envoie aussi pour cocher un plat.
- Les listes sont triées : dépenses par date décroissante, puis id ; repas par
  position puis id.
- Les membres archivés restent lisibles et acceptés dans une dépense existante
  ou une édition ; le front ne les propose pas pour une nouvelle dépense.

### Exemples de requêtes

```json
POST /api/v1/gifts
{
  "title": "Coffret thé",
  "amountCents": 2499,
  "payerId": 1,
  "payerIds": [1, 2],
  "spentOn": "2026-12-09",
  "recipientMemberIds": [3, 4],
  "recipientName": "",
  "url": "https://exemple.fr/coffret",
  "notes": "",
  "hiddenFromMemberIds": [5],
  "split": { "mode": "equal", "memberIds": [1, 2] }
}
```

```json
POST /api/v1/expenses
{
  "title": "Sapin",
  "amountCents": 3500,
  "payerId": 2,
  "spentOn": "2026-12-10",
  "category": "deco",
  "notes": "",
  "split": {
    "mode": "custom",
    "shares": [
      { "memberId": 1, "shareCents": 1750 },
      { "memberId": 2, "shareCents": 1750 }
    ]
  }
}
```

Réponse d'un cadeau ou d'un frais :

```json
{
  "id": 12,
  "kind": "gift",
  "title": "Coffret thé",
  "amountCents": 2499,
  "payerId": 1,
  "payerIds": [1],
  "payerContributions": [
    { "memberId": 1, "paidCents": 2499 }
  ],
  "spentOn": "2026-12-09",
  "category": "",
  "notes": "",
  "recipientMemberId": 2,
  "recipientMemberIds": [2],
  "recipientName": "",
  "url": "",
  "hiddenFromMemberIds": [3],
  "shares": [
    { "memberId": 1, "shareCents": 2499 }
  ]
}
```

```json
POST /api/v1/gift-ideas
{
  "title": "Rallonge de chantier",
  "url": "https://exemple.fr/rallonge",
  "notes": "25 m avec enrouleur",
  "recipientMemberId": 2
}
```

Réponse d'une idée :

```json
{
  "id": 4,
  "title": "Rallonge de chantier",
  "url": "https://exemple.fr/rallonge",
  "notes": "25 m avec enrouleur",
  "recipientMemberId": 2,
  "createdByMemberId": 1,
  "createdAt": "2026-12-09T10:00:00Z",
  "updatedAt": "2026-12-09T10:00:00Z"
}
```

### Format d'erreur

```json
{ "error": { "code": "last_admin", "message": "Impossible d'archiver le dernier administrateur actif." } }
```

Codes utilisés : `invalid_json`, `invalid_name`, `invalid_email`,
`invalid_role`, `invalid_color`, `invalid_id`, `invalid_amount`,
`invalid_split`, `invalid_expense`, `invalid_recipient`, `invalid_visibility`,
`invalid_label`, `invalid_date`, `invalid_time`, `invalid_title`,
`invalid_note`, `invalid_direction`, `invalid_kind`, `invalid_idea`,
`member_not_found`, `unauthenticated`, `forbidden`, `csrf`, `not_found`,
`email_exists`, `last_admin`, `inactive`, `internal`.

## 10. Authentification et sécurité

- **Keycloak** : realm `XMASCOUNT`, client confidentiel `xmascount-web`.
- **BFF** : le serveur exécute le flow authorization code + PKCE (S256) et
  dépose un cookie de session opaque `xmascount_session` (`HttpOnly`,
  `SameSite=Lax`, `Secure` si HTTPS). Aucun token OIDC n'est exposé au
  navigateur.
- **Sessions** : stockées dans SQLite, hash SHA-256 de l'identifiant, TTL
  configurable (`XMAS_SESSION_TTL`, 12 h par défaut). Purge au démarrage et
  après connexion.
- **CSRF** : les méthodes `POST`, `PUT`, `PATCH`, `DELETE` vérifient que
  l'en-tête `Origin` correspond à `XMAS_BASE_URL`. Les requêtes sans `Origin`
  sont autorisées (curl/scripts) car elles ne portent pas le cookie
  automatiquement.
- **Rattachement** : par `keycloak_sub`, puis par email, puis création
  automatique d'un membre. Le premier membre est admin.
- **Développement** : `XMAS_AUTH_MODE=none` crée un membre « Dev » admin et
  contourne Keycloak. **Interdit en production.**
- **En-têtes** : `X-Content-Type-Options`, `X-Frame-Options: DENY`,
  `Referrer-Policy: same-origin`.
- **Secrets** : uniquement par variables d'environnement. `.env` est ignoré
  par Git. Les valeurs du realm de dev sont explicitement non-production.

## 11. Design system

- **Rouge Noël** : `#9E1B32` (clair) / `#D64550` (sombre).
- **Vert sapin** : `#14532D` / `#2D6A4F`.
- **Doré** : `#C9A227` / `#E3C567`.
- **Fond crème** : `#FBF7EF` ; nuit sapin : `#0E1712`.
- Le doré est réservé aux accents, bordures, focus et grands titres. Le texte
  courant reste brun ou crème pour respecter le contraste.
- Typographie : Cormorant Garamond pour les titres, Inter pour le texte,
  auto-hébergées via `@fontsource` (pas de requête Google Fonts).
- Composants : shadcn-vue (style `vega`, base `reka`), Tailwind CSS 4,
  variables CSS dans `web/src/style.css`.
- Mode sombre : classe `.dark`, préférence système, bascule dans le menu
  utilisateur, mémorisée dans `localStorage`.
- Accessibilité : navigation clavier, labels de formulaire, focus visible
  doré, respect de `prefers-reduced-motion`.
- Responsive : navigation horizontale scrollable sur mobile, tableaux
  défilants, dialogues pleine largeur sur petit écran.

## 12. Architecture et arborescence

```text
cmd/server/               point d'entrée, flags, arrêt gracieux
internal/config/          configuration par variables d'environnement
internal/auth/            flow OIDC, sessions, CSRF, middleware
internal/domain/          modèles, répartition des parts, calcul du récapitulatif
internal/store/           SQLite, migrations, requêtes membres/sessions/dépenses/repas
  migrations/0001_init.sql
internal/httpapi/         routes Gin, handlers, validation, erreurs
  expenses.go             cadeaux + frais annexes
  recap.go                soldes et règlements
  meals.go                jours, repas et plats
internal/version/         version injectée par -ldflags
web/                      front Vue + embed.go + handler.go
  src/components/ui/      composants shadcn-vue générés
  src/components/layout/  shell, navigation
  src/components/common/  en-têtes, états vides
  src/components/expenses/ formulaire, répartition, carte de dépense
  src/components/meals/   formulaire jour/repas/plat
  src/views/              les six onglets
doc/specification.md      ce document
deploy/keycloak/          realm de développement
.github/workflows/ci.yml  CI Go + Web
```

Le binaire unique embarque `web/dist` via `//go:embed all:dist`. En
développement, Vite sert le front sur `:5173` et proxifie `/api`, `/auth` et
`/healthz` vers `:8080`. En production, un seul port sert l'API et le front.

## 13. Build, exécution, déploiement

### Variables d'environnement

| Variable | Défaut | Rôle |
|---|---|---|
| `XMAS_ADDR` | `:8080` | adresse d'écoute |
| `XMAS_DB` | `./data/xmascount.db` | fichier SQLite |
| `XMAS_BASE_URL` | `http://localhost:8080` | URL publique (cookies, redirections, CSRF) |
| `XMAS_AUTH_MODE` | `oidc` | `oidc` ou `none` (dev) |
| `XMAS_OIDC_ISSUER` | — | ex. `http://localhost:8081/realms/XMASCOUNT` |
| `XMAS_OIDC_CLIENT_ID` | — | `xmascount-web` |
| `XMAS_OIDC_CLIENT_SECRET` | — | secret du client |
| `XMAS_OIDC_ADMIN_ROLE` | `xmascount-admin` | rôle realm admin |
| `XMAS_SESSION_TTL` | `12h` | durée de vie de session |

### Commandes Make

| Commande | Effet |
|---|---|
| `make dev` | serveur Go + Vite, auth désactivée par défaut |
| `make dev-oidc` | idem avec Keycloak |
| `make run` | build complet + binaire embarqué sur `:8080` |
| `make build` | front + binaire `bin/xmascount` |
| `make build-for-linux` | binaire Linux (`LINUX_ARCH=amd64` par défaut) |
| `make build-for-linux-all` | Linux amd64 + arm64 |
| `make web-dev` | Vite seul |
| `make web-build` | build du front |
| `make test` | vet + tests Go + tests front + typecheck |
| `make lint` | golangci-lint |
| `make keycloak-up` | Keycloak de dev sur `:8081` |
| `make docker-up` | stack complète (profil `full`) |
| `make db-reset` | supprime la base de dev (confirmation) |

### Keycloak de développement

`compose.yaml` démarre Keycloak 26 sur `http://localhost:8081` et importe
`deploy/keycloak/realm-XMASCOUNT.json`. Comptes de test : `alice` / `alice`
(admin) et `bob` / `bob` (membre). Console d'administration : `admin` /
`admin`. Ces identifiants sont strictement réservés au développement.

### Docker

Le `Dockerfile` construit le front avec Node, puis le binaire Go statique, et
copie uniquement le binaire dans une image distroless. La base vit dans le
volume `/data`.

## 14. Tests

- **Domaine** : parts égales et personnalisées, reste de division, payeur non
  participant, validation cadeau/frais, soldes, somme nulle, règlements,
  `Expense.HiddenFrom`.
- **Store** : migrations, CRUD membres, email insensible à la casse, sessions
  valides/expirées/supprimées, rattachement Keycloak par sujet et par email,
  membre inactif, CRUD dépenses avec parts en transaction, visibilité des
  cadeaux et filtrage par viewer, colonne `status` absente, CRUD idées cadeaux
  et visibilité au destinataire, arbre des repas, cascade et réordonnancement.
- **HTTP** : `/me`, membres, cadeaux, frais, idées cadeaux, récapitulatif,
  jours/repas/plats, validation, protection du dernier admin, règles de
  visibilité, 404 JSON sur les routes API inconnues.
- **Front** : Vitest sur les helpers monétaires, la répartition, le tri des
  membres et des cadeaux, la recherche insensible aux accents ; `vue-tsc` en
  mode strict ; build Vite.
- **CI** : GitHub Actions exécute Go vet/test/lint et les tests/typecheck/build
  du front.
- **Manuel** : `make dev` sans Keycloak, puis `make keycloak-up && make dev-oidc`
  avec connexion alice/bob, ajout de membre, cadeau masqué, frais, récap, repas,
  archivage et déconnexion.

## 15. Roadmap

| Lot | Contenu | État |
|---|---|---|
| M0 | socle Go, config, SQLite, migrations, SPA embarquée | fait |
| M1 | auth Keycloak BFF, sessions, CSRF, `/me`, mode dev | fait |
| M2 | CRUD Famille, règles admin/archivage | fait |
| M3 | thème Noël, shell, navigation, placeholders, tests | fait |
| M4 | Cadeaux : API + UI | fait |
| M5 | Frais annexes : API + UI | fait |
| M6 | Récapitulatif : API + UI | fait |
| M7 | Repas : API + UI | fait |
| M8 | finitions, CI, tests front, déploiement | fait (E2E Keycloak à rejouer avec Docker) |
| M9 | idées cadeaux, tri des cadeaux, recherche de membres | fait |

## 16. Hors périmètre et évolutions

- **Multi-années** : ajouter `seasons(id, label, year, closed_at)` et
  `season_id` sur `expenses`, `meal_days` ; migrer les données existantes vers
  « Noël courant ».
- **Dépenses liées aux repas** : ajouter `meal_id` facultatif sur `expenses`.
- **Export** : CSV/PDF du récapitulatif.
- **Notifications** : rappel des plats non assignés, des soldes non réglés.
- **Pièces jointes** : photos de cadeaux ou de recettes (stockage local).
- **Rôles plus fins** : lecture seule, invités sans compte.
- **Plusieurs familles** : `families` + `family_id` partout, hors cible.

## 17. Points ouverts

- **Suppression** : décidé — tout membre authentifié peut supprimer un cadeau
  ou un frais (D9). Une restriction au créateur ou aux admins pourra être
  ajoutée si l'usage le justifie.
- **Mode « Noël clôturé » en lecture seule** : reporté avec le multi-années.
- **Lien direct « ajouter ce repas aux frais annexes »** : reporté ; les achats
  se saisissent dans l'onglet Frais annexes.
