<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { GiftIcon, PlusIcon, ScaleIcon, SparklesIcon, UsersIcon } from '@lucide/vue'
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
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useExpenses } from '@/composables/useExpenses'
import { useMembers } from '@/composables/useMembers'
import { ApiError } from '@/lib/api'
import { formatEuros } from '@/lib/format'
import type { Expense, GiftStatus } from '@/lib/types'

const year = new Date().getFullYear()
const status = ref<GiftStatus | 'all'>('all')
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
  filterByStatus,
} = useExpenses('gift')

const loading = computed(() => membersLoading.value || expensesLoading.value)
const error = computed(() => membersError.value || expensesError.value)
const filtered = computed(() => filterByStatus(status.value))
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

const statusFilters: { value: GiftStatus | 'all'; label: string }[] = [
  { value: 'all', label: 'Tous' },
  { value: 'idea', label: 'Idées' },
  { value: 'bought', label: 'Achetés' },
  { value: 'wrapped', label: 'Emballés' },
]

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

  <div class="mb-5 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
    <div class="christmas-card flex items-center gap-3 p-4">
      <span class="grid size-10 place-items-center rounded-xl bg-primary/10 text-primary">
        <GiftIcon class="size-5" />
      </span>
      <div>
        <p class="text-xs uppercase tracking-wide text-muted-foreground">Total</p>
        <p class="font-heading text-2xl font-semibold tabular-nums">{{ formatEuros(totalCents) }}</p>
      </div>
    </div>
    <div class="christmas-card flex items-center gap-3 p-4">
      <span class="grid size-10 place-items-center rounded-xl bg-gold/20 text-accent-foreground">
        <SparklesIcon class="size-5" />
      </span>
      <div>
        <p class="text-xs uppercase tracking-wide text-muted-foreground">Cadeaux</p>
        <p class="font-heading text-2xl font-semibold">{{ expenses.length }}</p>
      </div>
    </div>
    <div class="christmas-card flex items-center gap-3 p-4">
      <span class="grid size-10 place-items-center rounded-xl bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
        <UsersIcon class="size-5" />
      </span>
      <div>
        <p class="text-xs uppercase tracking-wide text-muted-foreground">Participants</p>
        <p class="font-heading text-2xl font-semibold">{{ participantCount }}</p>
      </div>
    </div>
    <div class="christmas-card flex items-center gap-3 p-4">
      <span class="grid size-10 place-items-center rounded-xl bg-muted text-muted-foreground">
        <ScaleIcon class="size-5" />
      </span>
      <div>
        <p class="text-xs uppercase tracking-wide text-muted-foreground">Part moyenne</p>
        <p class="font-heading text-2xl font-semibold tabular-nums">{{ formatEuros(averagePerParticipant) }}</p>
      </div>
    </div>
  </div>

  <div class="mb-4 flex flex-wrap items-center gap-2">
    <Button
      v-for="filter in statusFilters"
      :key="filter.value"
      size="sm"
      :variant="status === filter.value ? 'default' : 'outline'"
      @click="status = filter.value"
    >
      {{ filter.label }}
    </Button>
    <Badge v-if="filtered.length !== expenses.length" variant="outline" class="ml-auto">
      {{ filtered.length }} / {{ expenses.length }} affichés
    </Badge>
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

  <div v-else-if="filtered.length === 0" class="christmas-card flex flex-col items-center gap-4 px-6 py-14 text-center">
    <div class="grid size-16 place-items-center rounded-full bg-primary/10 text-primary ring-1 ring-gold/30">
      <GiftIcon class="size-7" />
    </div>
    <div>
      <h2 class="font-heading text-2xl font-semibold">
        {{ expenses.length === 0 ? 'Aucun cadeau pour le moment' : 'Aucun cadeau dans ce filtre' }}
      </h2>
      <p class="mt-1 max-w-md text-sm text-muted-foreground">
        {{ expenses.length === 0
          ? 'Ajoutez le premier cadeau, son prix et les personnes qui participent.'
          : 'Changez de filtre pour voir les autres cadeaux.' }}
      </p>
    </div>
    <Button v-if="expenses.length === 0 && activeMembers.length > 0" @click="openCreate">
      <PlusIcon class="size-4" />
      Ajouter un cadeau
    </Button>
  </div>

  <div v-else class="grid gap-3 sm:grid-cols-2">
    <ExpenseCard
      v-for="gift in filtered"
      :key="gift.id"
      :expense="gift"
      :members="members"
      kind="gift"
      @edit="openEdit"
      @remove="askDelete"
    />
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
