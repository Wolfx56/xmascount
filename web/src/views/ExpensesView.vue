<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { PlusIcon, ReceiptTextIcon, ScaleIcon, TagsIcon, WalletIcon } from '@lucide/vue'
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
import type { Expense, ExpenseCategory } from '@/lib/types'

const year = new Date().getFullYear()
const category = ref<ExpenseCategory | 'all'>('all')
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
} = useExpenses('extra')

const loading = computed(() => membersLoading.value || expensesLoading.value)
const error = computed(() => membersError.value || expensesError.value)
const filtered = computed(() =>
  category.value === 'all'
    ? expenses.value
    : expenses.value.filter((expense) => expense.category === category.value),
)
const totalCents = computed(() => expenses.value.reduce((total, expense) => total + expense.amountCents, 0))
const averageCents = computed(() =>
  expenses.value.length > 0 ? Math.round(totalCents.value / expenses.value.length) : 0,
)
const categoriesUsed = computed(() => {
  const set = new Set<string>()
  for (const expense of expenses.value) {
    if (expense.category) set.add(expense.category)
  }
  return set.size
})

const categories: { value: ExpenseCategory | 'all'; label: string }[] = [
  { value: 'all', label: 'Tous' },
  { value: 'deco', label: 'Décoration' },
  { value: 'transport', label: 'Transport' },
  { value: 'drinks', label: 'Boissons' },
  { value: 'packaging', label: 'Emballage' },
  { value: 'other', label: 'Autre' },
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
    toast.success('Frais supprimé.')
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
    window.location.assign('/auth/login?redirect=%2Ffrais')
    return
  }
  toast.error(err instanceof Error ? err.message : 'Une erreur est survenue.')
}
</script>

<template>
  <PageHeader
    :eyebrow="`Noël ${year}`"
    title="Frais annexes"
    description="Décoration, transport, boissons, emballage… tous les achats qui ne sont pas des cadeaux."
  >
    <template #actions>
      <Button :disabled="activeMembers.length === 0" @click="openCreate">
        <PlusIcon class="size-4" />
        Ajouter un frais
      </Button>
    </template>
  </PageHeader>

  <div class="mb-4 grid grid-cols-2 gap-2 sm:mb-5 sm:gap-3 lg:grid-cols-4">
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
        <WalletIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Total</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(totalCents) }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
        <ReceiptTextIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Frais</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ expenses.length }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-gold/20 text-accent-foreground">
        <TagsIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Catégories</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ categoriesUsed }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-muted text-muted-foreground">
        <ScaleIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Moyenne</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(averageCents) }}</p>
      </div>
    </div>
  </div>

  <div class="mb-4 flex flex-wrap items-center gap-2">
    <Button
      v-for="entry in categories"
      :key="entry.value"
      size="sm"
      :variant="category === entry.value ? 'default' : 'outline'"
      @click="category = entry.value"
    >
      {{ entry.label }}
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
    <div class="grid size-16 place-items-center rounded-full bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
      <ReceiptTextIcon class="size-7" />
    </div>
    <div>
      <h2 class="font-heading text-xl font-semibold sm:text-2xl">
        {{ expenses.length === 0 ? 'Aucun frais pour le moment' : 'Aucun frais dans cette catégorie' }}
      </h2>
      <p class="mt-1 max-w-md text-sm text-muted-foreground">
        {{ expenses.length === 0
          ? 'Ajoutez un premier achat annexe, avec son payeur et ses participants.'
          : 'Changez de catégorie pour voir les autres frais.' }}
      </p>
    </div>
    <Button v-if="expenses.length === 0 && activeMembers.length > 0" @click="openCreate">
      <PlusIcon class="size-4" />
      Ajouter un frais
    </Button>
  </div>

  <div v-else class="grid gap-3 sm:grid-cols-2">
    <ExpenseCard
      v-for="expense in filtered"
      :key="expense.id"
      :expense="expense"
      :members="members"
      kind="extra"
      @edit="openEdit"
      @remove="askDelete"
    />
  </div>

  <ExpenseDialog
    v-model:open="dialogOpen"
    kind="extra"
    :members="members"
    :expense="editing"
    @saved="onSaved"
  />

  <AlertDialog v-model:open="confirmOpen">
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle>Supprimer « {{ pendingDelete?.title }} » ?</AlertDialogTitle>
        <AlertDialogDescription>
          Le frais et sa répartition seront définitivement supprimés du récapitulatif.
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
