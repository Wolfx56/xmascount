<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { GiftIcon, PlusIcon, ScaleIcon, SparklesIcon, UsersIcon, WalletIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { RouterLink } from 'vue-router'

import PageHeader from '@/components/common/PageHeader.vue'
import ExpenseCard from '@/components/expenses/ExpenseCard.vue'
import ExpenseDialog from '@/components/expenses/ExpenseDialog.vue'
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
import { useExpenses } from '@/composables/useExpenses'
import { useMembers } from '@/composables/useMembers'
import { ApiError } from '@/lib/api'
import { formatEuros } from '@/lib/format'
import { filterGifts, sortGifts, type GiftSearchScope, type GiftSortMode } from '@/lib/gifts'
import type { Expense } from '@/lib/types'

const year = new Date().getFullYear()
const sortMode = ref<GiftSortMode>('recipient')
const search = ref('')
const searchScope = ref<GiftSearchScope>('all')
const dialogOpen = ref(false)
const editing = ref<Expense | null>(null)
const confirmOpen = ref(false)
const pendingDelete = ref<Expense | null>(null)
const deleting = ref(false)

const {
  members,
  activeMembers,
  loading: membersLoading,
  error: membersError,
  load: loadMembers,
} = useMembers()
const {
  expenses,
  loading: expensesLoading,
  error: expensesError,
  load: loadExpenses,
  remove,
} = useExpenses('gift')

const loading = computed(() => membersLoading.value || expensesLoading.value)
const error = computed(() => membersError.value || expensesError.value)
const totalCents = computed(() => expenses.value.reduce((total, gift) => total + gift.amountCents, 0))
const participantCount = computed(() => {
  const ids = new Set<number>()
  for (const gift of expenses.value) {
    for (const share of gift.shares) ids.add(share.memberId)
  }
  return ids.size
})
const averagePerParticipant = computed(() =>
  participantCount.value > 0 ? Math.round(totalCents.value / participantCount.value) : 0,
)
const filteredExpenses = computed(() =>
  filterGifts(expenses.value, members.value, search.value, searchScope.value),
)
const sortedExpenses = computed(() =>
  sortGifts(filteredExpenses.value, members.value, sortMode.value),
)
const searchPlaceholder = computed(() => {
  switch (searchScope.value) {
    case 'title':
      return 'Rechercher un titre…'
    case 'recipient':
      return 'Rechercher un destinataire…'
    case 'payer':
      return 'Rechercher un payeur…'
    default:
      return 'Rechercher un cadeau, un destinataire, un payeur…'
  }
})

onMounted(loadAll)

async function loadAll() {
  const results = await Promise.allSettled([loadMembers(true), loadExpenses()])
  for (const result of results) {
    if (result.status === 'rejected') notifyError(result.reason)
  }
}

function openCreate() {
  editing.value = null
  dialogOpen.value = true
}

function openEdit(expense: Expense) {
  editing.value = expense
  dialogOpen.value = true
}

async function onSaved() {
  try {
    await loadExpenses()
  } catch (err) {
    notifyError(err)
  }
}

function askDelete(expense: Expense) {
  pendingDelete.value = expense
  confirmOpen.value = true
}

async function confirmDelete() {
  const target = pendingDelete.value
  if (!target) return
  deleting.value = true
  try {
    await remove(target.id)
    toast.success('Cadeau supprimé.')
    confirmOpen.value = false
    pendingDelete.value = null
  } catch (err) {
    notifyError(err)
  } finally {
    deleting.value = false
  }
}

function notifyError(err: unknown) {
  if (err instanceof ApiError && err.status === 401) {
    window.location.assign('/auth/login?redirect=%2Fcadeaux')
    return
  }
  toast.error(err instanceof Error ? err.message : 'Une erreur est survenue.')
}
</script>

<template>
  <PageHeader
    :eyebrow="`Noël ${year}`"
    title="Cadeaux"
    description="Les cadeaux de Noël, leur destinataire, leur payeur et les personnes qui participent au financement."
  >
    <template #actions>
      <Button :disabled="activeMembers.length === 0" @click="openCreate">
        <PlusIcon class="size-4" />
        Ajouter un cadeau
      </Button>
    </template>
  </PageHeader>

  <div class="mb-4 grid grid-cols-2 gap-2 sm:mb-5 sm:gap-3 lg:grid-cols-4">
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
        <GiftIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Total</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(totalCents) }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-gold/20 text-accent-foreground">
        <SparklesIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Cadeaux</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ expenses.length }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
        <UsersIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Participants</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ participantCount }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-muted text-muted-foreground">
        <ScaleIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Part moyenne</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(averagePerParticipant) }}</p>
      </div>
    </div>
  </div>

  <div v-if="activeMembers.length === 0 && !loading" class="mb-4 rounded-xl border border-gold/40 bg-accent/50 p-4 text-sm">
    Aucun membre actif. Un administrateur doit d'abord ajouter la famille dans l'onglet
    <RouterLink to="/famille" class="font-medium underline underline-offset-2">Famille</RouterLink>.
  </div>

  <div v-if="loading" class="grid gap-3 sm:grid-cols-2">
    <Skeleton v-for="i in 4" :key="i" class="h-44 w-full rounded-2xl" />
  </div>

  <div v-else-if="error" class="christmas-card flex flex-col items-center gap-3 p-10 text-center">
    <p class="text-sm text-muted-foreground">{{ error }}</p>
    <Button variant="outline" @click="loadAll">Réessayer</Button>
  </div>

  <div v-else-if="expenses.length === 0" class="christmas-card flex flex-col items-center gap-4 px-6 py-14 text-center">
    <div class="grid size-16 place-items-center rounded-full bg-primary/10 text-primary ring-1 ring-gold/30">
      <GiftIcon class="size-7" />
    </div>
    <div>
      <h2 class="font-heading text-xl font-semibold sm:text-2xl">Aucun cadeau pour le moment</h2>
      <p class="mt-1 max-w-md text-sm text-muted-foreground">
        Ajoutez le premier cadeau, son prix et les personnes qui participent.
      </p>
    </div>
    <Button v-if="activeMembers.length > 0" @click="openCreate">
      <PlusIcon class="size-4" />
      Ajouter un cadeau
    </Button>
  </div>

  <div v-else class="grid gap-3">
    <div class="grid gap-2 sm:flex sm:flex-wrap sm:items-center">
      <Input
        v-model="search"
        type="search"
        :placeholder="searchPlaceholder"
        class="w-full sm:max-w-md"
        aria-label="Rechercher un cadeau"
      />
      <Select v-model="searchScope">
        <SelectTrigger class="w-full sm:w-[170px]" aria-label="Périmètre de recherche">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">Tout</SelectItem>
          <SelectItem value="title">Titre</SelectItem>
          <SelectItem value="recipient">Destinataire</SelectItem>
          <SelectItem value="payer">Payeur</SelectItem>
        </SelectContent>
      </Select>
      <p v-if="search" class="text-sm text-muted-foreground">
        {{ sortedExpenses.length }} sur {{ expenses.length }}
      </p>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2">
      <p class="text-sm text-muted-foreground">Trier les cadeaux</p>
      <div class="grid w-full grid-cols-2 gap-1 rounded-lg bg-muted/60 p-1 ring-1 ring-border/60 sm:flex sm:w-auto">
        <Button
          type="button"
          size="xs"
          :variant="sortMode === 'recipient' ? 'default' : 'ghost'"
          :aria-pressed="sortMode === 'recipient'"
          @click="sortMode = 'recipient'"
        >
          <UsersIcon class="size-3.5" />
          Par destinataire
        </Button>
        <Button
          type="button"
          size="xs"
          :variant="sortMode === 'payer' ? 'default' : 'ghost'"
          :aria-pressed="sortMode === 'payer'"
          @click="sortMode = 'payer'"
        >
          <WalletIcon class="size-3.5" />
          Par payeur
        </Button>
      </div>
    </div>

    <div
      v-if="sortedExpenses.length === 0"
      class="christmas-card flex flex-col items-center gap-3 px-6 py-12 text-center"
    >
      <p class="text-sm text-muted-foreground">
        Aucun cadeau ne correspond à « {{ search }} ».
      </p>
      <Button variant="outline" @click="search = ''">Effacer la recherche</Button>
    </div>

    <div v-else class="grid gap-3 sm:grid-cols-2">
      <ExpenseCard
        v-for="gift in sortedExpenses"
        :key="gift.id"
        :expense="gift"
        :members="members"
        kind="gift"
        @edit="openEdit"
        @remove="askDelete"
      />
    </div>
  </div>

  <ExpenseDialog
    v-model:open="dialogOpen"
    kind="gift"
    :members="members"
    :expense="editing"
    @saved="onSaved"
  />

  <AlertDialog v-model:open="confirmOpen">
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle>Supprimer « {{ pendingDelete?.title }} » ?</AlertDialogTitle>
        <AlertDialogDescription>
          Le cadeau et sa répartition seront définitivement supprimés du récapitulatif.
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
