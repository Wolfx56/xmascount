<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  ExternalLinkIcon,
  EyeOffIcon,
  GiftIcon,
  LightbulbIcon,
  PencilIcon,
  PlusIcon,
  SparklesIcon,
  Trash2Icon,
  UsersIcon,
} from '@lucide/vue'
import { toast } from 'vue-sonner'

import PageHeader from '@/components/common/PageHeader.vue'
import ExpenseDialog from '@/components/expenses/ExpenseDialog.vue'
import IdeaDialog from '@/components/ideas/IdeaDialog.vue'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { useGiftIdeas } from '@/composables/useGiftIdeas'
import { useMembers } from '@/composables/useMembers'
import { ApiError } from '@/lib/api'
import { filterIdeas, type IdeaSearchScope } from '@/lib/ideas'
import type { GiftIdea } from '@/lib/types'

const year = new Date().getFullYear()

const {
  members,
  memberById,
  loading: membersLoading,
  error: membersError,
  load: loadMembers,
} = useMembers()
const {
  ideas,
  loading: ideasLoading,
  error: ideasError,
  load: loadIdeas,
  remove,
} = useGiftIdeas()

const ideaDialogOpen = ref(false)
const editing = ref<GiftIdea | null>(null)
const search = ref('')
const searchScope = ref<IdeaSearchScope>('all')
const confirmOpen = ref(false)
const pendingDelete = ref<GiftIdea | null>(null)
const deleting = ref(false)

const giftDialogOpen = ref(false)
const convertingIdea = ref<GiftIdea | null>(null)

const loading = computed(() => membersLoading.value || ideasLoading.value)
const error = computed(() => membersError.value || ideasError.value)
const withRecipientCount = computed(
  () =>
    ideas.value.filter(
      (idea) => (idea.recipientMemberIds?.length ?? 0) > 0 || idea.recipientName,
    ).length,
)
const withoutRecipientCount = computed(() => ideas.value.length - withRecipientCount.value)
const filteredIdeas = computed(() =>
  filterIdeas(ideas.value, members.value, search.value, searchScope.value),
)
const searchPlaceholder = computed(() => {
  switch (searchScope.value) {
    case 'title':
      return 'Rechercher un titre…'
    case 'recipient':
      return 'Rechercher un destinataire…'
    case 'author':
      return 'Rechercher un auteur…'
    default:
      return 'Rechercher une idée, un destinataire…'
  }
})

const giftPreset = computed(() => {
  const idea = convertingIdea.value
  if (!idea) return null
  return {
    title: idea.title,
    url: idea.url ?? '',
    recipientMemberIds: idea.recipientMemberIds ?? [],
    recipientName: idea.recipientName ?? '',
  }
})

onMounted(loadAll)

async function loadAll() {
  const results = await Promise.allSettled([loadMembers(true), loadIdeas()])
  for (const result of results) {
    if (result.status === 'rejected') notifyError(result.reason)
  }
}

function openCreate() {
  editing.value = null
  ideaDialogOpen.value = true
}

function openEdit(idea: GiftIdea) {
  editing.value = idea
  ideaDialogOpen.value = true
}

async function onSaved() {
  try {
    await loadIdeas()
  } catch (err) {
    notifyError(err)
  }
}

function recipientLabel(idea: GiftIdea): string {
  const ids = idea.recipientMemberIds?.length
    ? idea.recipientMemberIds
    : idea.recipientMemberId
      ? [idea.recipientMemberId]
      : []
  if (ids.length > 0) {
    return ids
      .map((id) => memberById.value.get(id)?.name ?? 'Membre inconnu')
      .join(', ')
  }
  return idea.recipientName || 'Sans destinataire'
}

function hiddenBadgeLabel(idea: GiftIdea): string {
  const count = idea.recipientMemberIds?.length ?? (idea.recipientMemberId ? 1 : 0)
  return count > 1 ? 'Masquée aux destinataires' : 'Masquée au destinataire'
}

function addedByLabel(idea: GiftIdea): string {
  if (!idea.createdByMemberId) return ''
  return memberById.value.get(idea.createdByMemberId)?.name ?? ''
}

function askDelete(idea: GiftIdea) {
  pendingDelete.value = idea
  confirmOpen.value = true
}

async function confirmDelete() {
  const target = pendingDelete.value
  if (!target) return
  deleting.value = true
  try {
    await remove(target.id)
    toast.success('Idée supprimée.')
    confirmOpen.value = false
    pendingDelete.value = null
  } catch (err) {
    notifyError(err)
  } finally {
    deleting.value = false
  }
}

function convertToGift(idea: GiftIdea) {
  convertingIdea.value = idea
  giftDialogOpen.value = true
}

async function onGiftSaved() {
  const idea = convertingIdea.value
  convertingIdea.value = null
  if (!idea) return
  try {
    await remove(idea.id)
    toast.success('Cadeau créé. L’idée a été retirée de la liste.')
  } catch (err) {
    notifyError(err)
    try {
      await loadIdeas()
    } catch (reloadErr) {
      notifyError(reloadErr)
    }
  }
}

function notifyError(err: unknown) {
  if (err instanceof ApiError && err.status === 401) {
    window.location.assign('/auth/login?redirect=%2Fidees')
    return
  }
  toast.error(err instanceof Error ? err.message : 'Une erreur est survenue.')
}
</script>

<template>
  <PageHeader
    :eyebrow="`Noël ${year}`"
    title="Idées cadeaux"
    description="Les idées glanées au fil de l’année. Une idée n’est pas encore un cadeau : elle devient une dépense seulement quand vous la transformez."
  >
    <template #actions>
      <Button @click="openCreate">
        <PlusIcon class="size-4" />
        Ajouter une idée
      </Button>
    </template>
  </PageHeader>

  <div class="mb-4 grid grid-cols-2 gap-2 sm:mb-5 sm:gap-3 sm:grid-cols-3">
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
        <LightbulbIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Idées</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ ideas.length }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-gold/20 text-accent-foreground">
        <UsersIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Avec destinataire</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ withRecipientCount }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
        <SparklesIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Sans destinataire</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ withoutRecipientCount }}</p>
      </div>
    </div>
  </div>

  <div class="mb-4 flex gap-3 rounded-xl border border-gold/40 bg-accent/50 p-4 text-sm">
    <EyeOffIcon class="mt-0.5 size-5 shrink-0 text-gold" />
    <div>
      <p class="font-medium">Les idées restent secrètes pour leurs destinataires.</p>
      <p class="mt-0.5 text-muted-foreground">
        Une idée associée à un ou plusieurs membres n’apparaît pas dans leur liste. Vous pouvez
        ensuite la transformer en cadeau : le prix, le payeur et la répartition seront demandés.
      </p>
    </div>
  </div>

  <div v-if="loading" class="grid gap-3 sm:grid-cols-2">
    <Skeleton v-for="i in 4" :key="i" class="h-44 w-full rounded-2xl" />
  </div>

  <div v-else-if="error" class="christmas-card flex flex-col items-center gap-3 p-10 text-center">
    <p class="text-sm text-muted-foreground">{{ error }}</p>
    <Button variant="outline" @click="loadAll">Réessayer</Button>
  </div>

  <div v-else-if="ideas.length === 0" class="christmas-card flex flex-col items-center gap-4 px-6 py-14 text-center">
    <div class="grid size-16 place-items-center rounded-full bg-primary/10 text-primary ring-1 ring-gold/30">
      <LightbulbIcon class="size-7" />
    </div>
    <div>
      <h2 class="font-heading text-xl font-semibold sm:text-2xl">Aucune idée pour le moment</h2>
      <p class="mt-1 max-w-md text-sm text-muted-foreground">
        Notez les idées au fil de l’année : un lien, une taille, une référence. Elles seront
        prêtes au moment de choisir les cadeaux.
      </p>
    </div>
    <Button @click="openCreate">
      <PlusIcon class="size-4" />
      Ajouter une idée
    </Button>
  </div>

  <div v-else class="grid gap-3">
    <div class="grid gap-2 sm:flex sm:flex-wrap sm:items-center">
      <Input
        v-model="search"
        type="search"
        :placeholder="searchPlaceholder"
        class="w-full sm:max-w-md"
        aria-label="Rechercher une idée cadeau"
      />
      <Select v-model="searchScope">
        <SelectTrigger class="w-full sm:w-[170px]" aria-label="Périmètre de recherche">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">Tout</SelectItem>
          <SelectItem value="title">Titre</SelectItem>
          <SelectItem value="recipient">Destinataire</SelectItem>
          <SelectItem value="author">Auteur</SelectItem>
        </SelectContent>
      </Select>
      <p v-if="search" class="text-sm text-muted-foreground">
        {{ filteredIdeas.length }} sur {{ ideas.length }}
      </p>
    </div>

    <div
      v-if="filteredIdeas.length === 0"
      class="christmas-card flex flex-col items-center gap-3 px-6 py-12 text-center"
    >
      <p class="text-sm text-muted-foreground">
        Aucune idée ne correspond à « {{ search }} ».
      </p>
      <Button variant="outline" @click="search = ''">Effacer la recherche</Button>
    </div>

    <div v-else class="grid gap-3 sm:grid-cols-2">
      <article
        v-for="idea in filteredIdeas"
      :key="idea.id"
      class="christmas-card flex min-w-0 flex-col gap-3 p-3 transition-shadow hover:shadow-md sm:p-4"
    >
      <div class="flex items-start gap-3">
        <span class="grid size-10 shrink-0 place-items-center rounded-xl bg-primary/10 text-primary">
          <LightbulbIcon class="size-5" />
        </span>
        <div class="min-w-0 flex-1">
          <h3 class="break-words font-medium leading-tight">{{ idea.title }}</h3>
          <div class="mt-1 flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
            <Badge variant="outline" class="h-5 gap-1">
              <UsersIcon class="size-3" />
              {{ recipientLabel(idea) }}
            </Badge>
            <Badge v-if="(idea.recipientMemberIds?.length ?? 0) > 0 || idea.recipientMemberId" variant="outline" class="h-5 gap-1">
              <EyeOffIcon class="size-3" />
              {{ hiddenBadgeLabel(idea) }}
            </Badge>
          </div>
        </div>
      </div>

      <p v-if="idea.notes" class="line-clamp-3 text-sm text-muted-foreground">{{ idea.notes }}</p>

      <p v-if="addedByLabel(idea)" class="text-xs text-muted-foreground">
        Ajoutée par {{ addedByLabel(idea) }}
      </p>

      <div class="mt-auto flex flex-wrap items-center justify-between gap-2">
        <Button size="sm" variant="outline" @click="convertToGift(idea)">
          <GiftIcon class="size-4" />
          Créer le cadeau
        </Button>
        <div class="flex gap-0.5">
          <Button
            v-if="idea.url"
            variant="ghost"
            size="icon-sm"
            as="a"
            :href="idea.url"
            target="_blank"
            rel="noopener noreferrer"
            aria-label="Ouvrir le lien"
          >
            <ExternalLinkIcon class="size-4" />
          </Button>
          <Button variant="ghost" size="icon-sm" aria-label="Modifier" @click="openEdit(idea)">
            <PencilIcon class="size-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon-sm"
            class="text-destructive hover:text-destructive"
            aria-label="Supprimer"
            @click="askDelete(idea)"
          >
            <Trash2Icon class="size-4" />
          </Button>
        </div>
      </div>
    </article>
    </div>
  </div>

  <IdeaDialog
    v-model:open="ideaDialogOpen"
    :idea="editing"
    :members="members"
    @saved="onSaved"
  />

  <ExpenseDialog
    v-model:open="giftDialogOpen"
    kind="gift"
    :members="members"
    :preset="giftPreset"
    @saved="onGiftSaved"
  />

  <AlertDialog v-model:open="confirmOpen">
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle>Supprimer « {{ pendingDelete?.title }} » ?</AlertDialogTitle>
        <AlertDialogDescription>
          L’idée sera définitivement retirée de la liste. Aucun cadeau ni montant n’est concerné.
        </AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter>
        <AlertDialogCancel>Annuler</AlertDialogCancel>
        <AlertDialogAction
          class="bg-destructive text-white hover:bg-destructive/90"
          :disabled="deleting"
          @click="confirmDelete"
        >
          {{ deleting ? 'Suppression…' : 'Supprimer' }}
        </AlertDialogAction>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
