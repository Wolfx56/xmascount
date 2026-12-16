<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  CheckCircle2Icon,
  CheckIcon,
  EyeOffIcon,
  GiftIcon,
  LoaderCircleIcon,
  PencilIcon,
  PlusIcon,
  ReceiptTextIcon,
  RefreshCwIcon,
  ScaleIcon,
  Undo2Icon,
  UsersIcon,
  UtensilsCrossedIcon,
  WalletIcon,
} from '@lucide/vue'
import { toast } from 'vue-sonner'

import PageHeader from '@/components/common/PageHeader.vue'
import PaymentDialog from '@/components/recap/PaymentDialog.vue'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { ApiError, api } from '@/lib/api'
import { formatEuros, formatShortDate, initials, textColorFor } from '@/lib/format'
import type {
  Expense,
  Member,
  RecapBalance,
  RecapResponse,
  RecapSettlement,
  Reimbursement,
} from '@/lib/types'

const year = new Date().getFullYear()
const recap = ref<RecapResponse | null>(null)
const loading = ref(true)
const error = ref<string | null>(null)
const busySettlement = ref<string | null>(null)
const undoingID = ref<number | null>(null)
const paymentOpen = ref(false)
const paymentPreset = ref<{ fromMemberId?: number; toMemberId?: number; amountCents?: number } | null>(null)

const categoryLabel: Record<string, string> = {
  deco: 'Décoration',
  transport: 'Transport',
  drinks: 'Boissons',
  packaging: 'Emballage',
  other: 'Autre',
}

const membersById = computed(() => {
  const map = new Map<number, Member>()
  for (const member of recap.value?.members ?? []) map.set(member.id, member)
  return map
})
const balances = computed(() => {
  const list = [...(recap.value?.balances ?? [])]
  return list
    .filter((balance) => balance.member.active || balance.balanceCents !== 0)
    .sort((a, b) => {
      if (a.member.active !== b.member.active) return a.member.active ? -1 : 1
      return a.member.name.localeCompare(b.member.name, 'fr')
    })
})
const settlements = computed(() =>
  (recap.value?.settlements ?? []).map((settlement) => ({
    ...settlement,
    from: membersById.value.get(settlement.fromMemberId),
    to: membersById.value.get(settlement.toMemberId),
  })),
)
const reimbursements = computed(() =>
  (recap.value?.reimbursements ?? []).map((entry) => ({
    ...entry,
    from: membersById.value.get(entry.fromMemberId),
    to: membersById.value.get(entry.toMemberId),
  })),
)
const expenses = computed(() => recap.value?.expenses ?? [])
const meals = computed(() => recap.value?.meals ?? [])
const totals = computed(() => recap.value?.totals)
const activeCount = computed(() => (recap.value?.members ?? []).filter((member) => member.active).length)
const creditorCount = computed(() => balances.value.filter((balance) => balance.balanceCents > 0).length)
const debtorCount = computed(() => balances.value.filter((balance) => balance.balanceCents < 0).length)
const canRecordPayment = computed(
  () =>
    balances.value.some((balance) => balance.balanceCents < 0) &&
    balances.value.some((balance) => balance.balanceCents > 0),
)

onMounted(() => loadRecap())

async function loadRecap(showLoading = true) {
  if (showLoading) loading.value = true
  try {
    recap.value = await api.get<RecapResponse>('/recap')
    error.value = null
  } catch (err) {
    if (showLoading) {
      error.value = err instanceof Error ? err.message : 'Impossible de charger le récapitulatif.'
    }
    notifyError(err)
  } finally {
    loading.value = false
  }
}

function settlementKey(settlement: RecapSettlement): string {
  return `${settlement.fromMemberId}-${settlement.toMemberId}-${settlement.amountCents}`
}

async function markSettled(settlement: RecapSettlement) {
  if (busySettlement.value) return
  busySettlement.value = settlementKey(settlement)
  try {
    await api.post('/reimbursements', {
      fromMemberId: settlement.fromMemberId,
      toMemberId: settlement.toMemberId,
      amountCents: settlement.amountCents,
    })
    toast.success('Remboursement enregistré.')
    await loadRecap(false)
  } catch (err) {
    notifyError(err)
    await loadRecap(false)
  } finally {
    busySettlement.value = null
  }
}

function openPayment(settlement?: RecapSettlement) {
  paymentPreset.value = settlement
    ? {
        fromMemberId: settlement.fromMemberId,
        toMemberId: settlement.toMemberId,
        amountCents: settlement.amountCents,
      }
    : null
  paymentOpen.value = true
}

function onPaymentSaved(_reimbursement: Reimbursement) {
  toast.success('Paiement enregistré.')
  void loadRecap(false)
}

function onPaymentStale() {
  void loadRecap(false)
}

async function undoReimbursement(entry: { id: number }) {
  if (undoingID.value !== null) return
  undoingID.value = entry.id
  try {
    await api.delete(`/reimbursements/${entry.id}`)
    toast.success('Remboursement annulé.')
    await loadRecap(false)
  } catch (err) {
    notifyError(err)
    await loadRecap(false)
  } finally {
    undoingID.value = null
  }
}

function hasReimbursementAdjustments(balance: RecapBalance): boolean {
  return balance.reimbursedSentCents > 0 || balance.reimbursedReceivedCents > 0
}

function balanceClass(balance: RecapBalance): string {
  if (balance.balanceCents > 0) return 'text-pine dark:text-emerald-400'
  if (balance.balanceCents < 0) return 'text-destructive'
  return 'text-muted-foreground'
}

function memberName(id: number): string {
  return membersById.value.get(id)?.name ?? 'Membre inconnu'
}

function recipientLabel(expense: Expense): string {
  const ids = expense.recipientMemberIds?.length
    ? expense.recipientMemberIds
    : expense.recipientMemberId
      ? [expense.recipientMemberId]
      : []
  if (ids.length > 0) {
    return ids.map(memberName).sort((a, b) => a.localeCompare(b, 'fr', { sensitivity: 'base' })).join(', ')
  }
  return expense.recipientName ?? ''
}

function payerContributions(expense: Expense) {
  return expense.payerContributions?.length
    ? expense.payerContributions
    : [{ memberId: expense.payerId, paidCents: expense.amountCents }]
}

function sharesLabel(shares: Expense['shares'], memberId: number): string {
  const share = shares.find((entry) => entry.memberId === memberId)
  return `${memberName(memberId)} : ${formatEuros(share?.shareCents ?? 0)}`
}

function notifyError(err: unknown) {
  if (err instanceof ApiError && err.status === 401) {
    window.location.assign('/auth/login?redirect=%2Frecap')
    return
  }
  toast.error(err instanceof Error ? err.message : 'Une erreur est survenue.')
}
</script>

<template>
  <PageHeader
    :eyebrow="`Noël ${year}`"
    title="Récapitulatif"
    description="Qui a payé quoi, qui doit combien et à qui rembourser. Les calculs sont faits en centimes."
  >
    <template #actions>
      <Button variant="outline" :disabled="loading" @click="loadRecap">
        <RefreshCwIcon class="size-4" :class="loading ? 'animate-spin' : ''" />
        Rafraîchir
      </Button>
    </template>
  </PageHeader>

  <div v-if="loading" class="grid grid-cols-2 gap-2 sm:gap-3 lg:grid-cols-5">
    <Skeleton v-for="i in 5" :key="i" class="h-20 w-full rounded-2xl sm:h-24" />
  </div>

  <div v-else-if="error" class="christmas-card flex flex-col items-center gap-3 p-10 text-center">
    <p class="text-sm text-muted-foreground">{{ error }}</p>
    <Button variant="outline" @click="loadRecap">Réessayer</Button>
  </div>

  <template v-else-if="recap">
    <div class="mb-4 grid grid-cols-2 gap-2 sm:mb-5 sm:gap-3 lg:grid-cols-5">
      <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
        <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
          <WalletIcon class="size-5" />
        </span>
        <div>
          <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Dépenses</p>
          <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(totals?.expensesCents ?? 0) }}</p>
        </div>
      </div>
      <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
        <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-gold/20 text-accent-foreground">
          <GiftIcon class="size-5" />
        </span>
        <div>
          <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Cadeaux</p>
          <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(totals?.giftsCents ?? 0) }}</p>
        </div>
      </div>
      <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
        <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
          <ReceiptTextIcon class="size-5" />
        </span>
        <div>
          <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Frais annexes</p>
          <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(totals?.extrasCents ?? 0) }}</p>
        </div>
      </div>
      <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
        <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
          <UtensilsCrossedIcon class="size-5" />
        </span>
        <div>
          <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Repas</p>
          <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(totals?.mealsCents ?? 0) }}</p>
        </div>
      </div>
      <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
        <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-muted text-muted-foreground">
          <UsersIcon class="size-5" />
        </span>
        <div>
          <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Membres actifs</p>
          <p class="font-heading text-xl font-semibold sm:text-2xl">{{ activeCount }}</p>
        </div>
      </div>
    </div>

    <div class="grid gap-4 lg:grid-cols-[1.1fr_0.9fr]">
      <section class="christmas-card p-4 sm:p-5">
        <div class="mb-3 flex items-center justify-between gap-2">
          <h2 class="font-heading text-xl font-semibold">Soldes</h2>
          <div class="flex gap-2 text-xs text-muted-foreground">
            <span>{{ creditorCount }} créancier{{ creditorCount > 1 ? 's' : '' }}</span>
            <span aria-hidden="true">·</span>
            <span>{{ debtorCount }} débiteur{{ debtorCount > 1 ? 's' : '' }}</span>
          </div>
        </div>
        <p class="mb-3 text-xs text-muted-foreground">
          Pour chaque personne : total payé − part attribuée = solde net.
        </p>
        <div v-if="balances.length === 0" class="py-8 text-center text-sm text-muted-foreground">
          Aucun membre à afficher.
        </div>
        <div v-else class="grid gap-2 sm:grid-cols-2">
          <div
            v-for="balance in balances"
            :key="balance.member.id"
            class="rounded-xl border border-border/70 bg-background/60 p-3"
          >
            <div class="flex items-center gap-2">
              <Avatar class="size-8">
                <AvatarFallback
                  :style="{ backgroundColor: balance.member.color, color: textColorFor(balance.member.color) }"
                  class="text-xs font-semibold"
                >
                  {{ initials(balance.member.name) }}
                </AvatarFallback>
              </Avatar>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-medium">{{ balance.member.name }}</p>
              </div>
              <Badge v-if="!balance.member.active" variant="outline" class="text-[10px]">Archivé</Badge>
            </div>
            <div class="mt-2 rounded-lg bg-muted/40 px-2.5 py-2">
              <p class="text-[11px] text-muted-foreground">Solde restant</p>
              <p class="mt-0.5 flex flex-wrap items-baseline gap-x-1 text-xs tabular-nums">
                <span>Payé {{ formatEuros(balance.paidCents) }}</span>
                <span aria-hidden="true">−</span>
                <span>part {{ formatEuros(balance.owedCents) }}</span>
                <template v-if="hasReimbursementAdjustments(balance)">
                  <template v-if="balance.reimbursedSentCents > 0">
                    <span aria-hidden="true">+</span>
                    <span>versé {{ formatEuros(balance.reimbursedSentCents) }}</span>
                  </template>
                  <template v-if="balance.reimbursedReceivedCents > 0">
                    <span aria-hidden="true">−</span>
                    <span>reçu {{ formatEuros(balance.reimbursedReceivedCents) }}</span>
                  </template>
                </template>
                <span aria-hidden="true">=</span>
                <span class="font-semibold" :class="balanceClass(balance)">
                  {{ formatEuros(balance.balanceCents) }}
                </span>
              </p>
            </div>
            <p class="mt-2 flex items-baseline justify-between gap-2">
              <span class="text-xs font-medium" :class="balanceClass(balance)">
                <template v-if="balance.balanceCents > 0">À recevoir</template>
                <template v-else-if="balance.balanceCents < 0">À payer</template>
                <template v-else>Compte équilibré</template>
              </span>
            </p>
          </div>
        </div>
      </section>

      <section class="christmas-card p-4 sm:p-5">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <h2 class="font-heading text-xl font-semibold">Remboursements</h2>
          <div class="flex flex-wrap items-center gap-2">
            <Badge v-if="settlements.length > 0" variant="outline">
              {{ settlements.length }} restant{{ settlements.length > 1 ? 's' : '' }}
            </Badge>
            <Button v-if="canRecordPayment" size="sm" variant="outline" @click="openPayment()">
              <PlusIcon class="size-4" />
              Enregistrer un paiement
            </Button>
          </div>
        </div>
        <p class="mb-3 rounded-lg bg-muted/40 px-3 py-2 text-xs text-muted-foreground">
          Étapes gloutonnes : le débiteur au solde le plus négatif rembourse le créancier au solde
          le plus positif. Cochez une étape quand le remboursement a eu lieu : elle est déduite des
          soldes et les étapes suivantes sont recalculées. Vous pouvez aussi enregistrer un montant
          partiel ou un virement qui ne suit pas l’étape proposée.
        </p>
        <div v-if="settlements.length === 0" class="flex flex-col items-center gap-2 py-8 text-center">          <div class="grid size-12 place-items-center rounded-full bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
            <CheckCircle2Icon class="size-6" />
          </div>
          <p class="text-sm font-medium">
            {{ reimbursements.length > 0 ? 'Tout est remboursé' : 'Tout le monde est quitte' }}
          </p>
          <p class="text-xs text-muted-foreground">
            {{ reimbursements.length > 0
              ? 'Les soldes restants sont à zéro.'
              : 'Aucun remboursement nécessaire pour le moment.' }}
          </p>
        </div>
        <ol v-else class="space-y-2" aria-label="Ordre des remboursements">
          <li
            v-for="(settlement, index) in settlements"
            :key="`${settlementKey(settlement)}-${index}`"
            class="rounded-xl border bg-background/60 p-3"
            :class="index === 0 ? 'border-gold/70 ring-2 ring-gold/30' : 'border-border/70'"
          >
            <div class="flex items-start gap-2">
              <Badge variant="outline" class="mt-0.5 shrink-0 tabular-nums">Étape {{ index + 1 }}</Badge>
              <div class="min-w-0 flex-1">
                <p class="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-sm">
                  <Avatar class="size-6 shrink-0">
                    <AvatarFallback
                      :style="{ backgroundColor: settlement.from?.color, color: textColorFor(settlement.from?.color ?? '') }"
                      class="text-[9px] font-semibold"
                    >
                      {{ initials(settlement.from?.name ?? '?') }}
                    </AvatarFallback>
                  </Avatar>
                  <span class="break-words font-medium">{{ settlement.from?.name ?? 'Membre inconnu' }}</span>
                  <span class="shrink-0 text-muted-foreground">doit</span>
                  <span class="shrink-0 whitespace-nowrap font-semibold tabular-nums">{{ formatEuros(settlement.amountCents) }}</span>
                  <span class="shrink-0 text-muted-foreground">à</span>
                  <Avatar class="size-6 shrink-0">
                    <AvatarFallback
                      :style="{ backgroundColor: settlement.to?.color, color: textColorFor(settlement.to?.color ?? '') }"
                      class="text-[9px] font-semibold"
                    >
                      {{ initials(settlement.to?.name ?? '?') }}
                    </AvatarFallback>
                  </Avatar>
                  <span class="break-words font-medium">{{ settlement.to?.name ?? 'Membre inconnu' }}</span>
                </p>
              </div>
            </div>
            <div class="mt-2.5 grid grid-cols-2 gap-2">
              <Button
                size="sm"
                variant="ghost"
                :disabled="busySettlement !== null"
                :aria-label="`Enregistrer un autre montant pour le remboursement de ${settlement.from?.name ?? 'ce membre'} à ${settlement.to?.name ?? 'ce membre'}`"
                @click="openPayment(settlement)"
              >
                <PencilIcon class="size-4" />
                Autre montant
              </Button>
              <Button
                size="sm"
                variant="outline"
                :disabled="busySettlement !== null"
                :aria-label="`Marquer le remboursement de ${settlement.from?.name ?? 'ce membre'} à ${settlement.to?.name ?? 'ce membre'} comme effectué`"
                @click="markSettled(settlement)"
              >
                <LoaderCircleIcon
                  v-if="busySettlement === settlementKey(settlement)"
                  class="size-4 animate-spin"
                />
                <CheckIcon v-else class="size-4" />
                Remboursé
              </Button>
            </div>
          </li>
        </ol>

        <div v-if="reimbursements.length > 0" class="mt-4 border-t border-border/60 pt-3">
          <div class="mb-2 flex items-center justify-between gap-2">
            <h3 class="text-sm font-medium text-muted-foreground">Déjà remboursés</h3>
            <Badge variant="outline">{{ reimbursements.length }}</Badge>
          </div>
          <ul class="space-y-2" aria-label="Remboursements effectués">
            <li
              v-for="entry in reimbursements"
              :key="entry.id"
              class="flex items-start gap-2 rounded-xl border border-border/60 bg-muted/40 p-2.5 opacity-60"
            >
              <CheckCircle2Icon class="mt-0.5 size-4 shrink-0 text-pine dark:text-emerald-400" />
              <div class="min-w-0 flex-1">
                <p class="flex flex-wrap items-baseline gap-x-1 text-sm line-through">
                  <span class="min-w-0 break-words font-medium">{{ entry.from?.name ?? 'Membre inconnu' }}</span>
                  <span class="shrink-0 text-muted-foreground">a remboursé</span>
                  <span class="shrink-0 whitespace-nowrap font-semibold tabular-nums">{{ formatEuros(entry.amountCents) }}</span>
                  <span class="shrink-0 text-muted-foreground">à</span>
                  <span class="min-w-0 break-words font-medium">{{ entry.to?.name ?? 'Membre inconnu' }}</span>
                </p>
                <p
                  v-if="entry.paidOn || entry.note"
                  class="mt-0.5 flex flex-wrap items-baseline gap-x-2 text-xs text-muted-foreground"
                >
                  <span>{{ formatShortDate(entry.paidOn) }}</span>
                  <span v-if="entry.note" class="min-w-0 break-words" :title="entry.note">· {{ entry.note }}</span>
                </p>
              </div>
              <Button
                variant="ghost"
                size="icon-sm"
                :disabled="undoingID !== null"
                :aria-label="`Annuler le remboursement de ${entry.from?.name ?? 'ce membre'} à ${entry.to?.name ?? 'ce membre'}`"
                title="Annuler ce remboursement"
                @click="undoReimbursement(entry)"
              >
                <LoaderCircleIcon v-if="undoingID === entry.id" class="size-4 animate-spin" />
                <Undo2Icon v-else class="size-4" />
              </Button>
            </li>
          </ul>
        </div>

        <div class="mt-4 flex items-center gap-2 text-xs text-muted-foreground">
          <ScaleIcon class="size-4 text-gold" />
          Proposition calculée automatiquement à partir des soldes restants.
        </div>
      </section>
    </div>

    <section class="christmas-card mt-4 overflow-hidden">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-border/60 px-4 py-3">
        <div class="flex items-center gap-2">
          <UtensilsCrossedIcon class="size-5 text-primary" />
          <h2 class="font-heading text-xl font-semibold">Repas</h2>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-xs tabular-nums text-muted-foreground">{{ formatEuros(totals?.mealsCents ?? 0) }}</span>
          <Badge variant="outline">{{ meals.length }}</Badge>
        </div>
      </div>
      <div v-if="meals.length === 0" class="px-4 py-8 text-center text-sm text-muted-foreground">
        Aucun plat avec un prix pour le moment. Ajoutez un prix aux plats dans l’onglet Repas
        pour les inclure aux comptes.
      </div>
      <template v-else>
        <div class="divide-y divide-border/60 md:hidden">
          <article v-for="meal in meals" :key="`mobile-meal-${meal.id}`" class="grid gap-2 p-4">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <p class="break-words font-medium">{{ meal.title }}</p>
                <p class="mt-0.5 text-xs text-muted-foreground">
                  {{ meal.dayLabel }} · {{ meal.mealLabel }}<template v-if="meal.dayDate"> · {{ formatShortDate(meal.dayDate) }}</template>
                </p>
              </div>
              <p class="shrink-0 font-medium tabular-nums">{{ formatEuros(meal.amountCents) }}</p>
            </div>
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <Avatar class="size-5 shrink-0">
                <AvatarFallback
                  :style="{ backgroundColor: membersById.get(meal.memberId)?.color, color: textColorFor(membersById.get(meal.memberId)?.color ?? '') }"
                  class="text-[8px] font-semibold"
                >
                  {{ initials(memberName(meal.memberId)) }}
                </AvatarFallback>
              </Avatar>
              <span class="break-words">Payé par {{ memberName(meal.memberId) }}</span>
            </div>
            <div class="flex flex-wrap gap-1">
              <Badge v-for="share in meal.shares" :key="share.memberId" variant="outline" class="font-normal">
                {{ sharesLabel(meal.shares, share.memberId) }}
              </Badge>
            </div>
          </article>
        </div>
        <div class="hidden overflow-x-auto md:block">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Jour / repas</TableHead>
              <TableHead>Plat</TableHead>
              <TableHead class="text-right">Prix</TableHead>
              <TableHead>Payé par</TableHead>
              <TableHead>Répartition</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="meal in meals" :key="meal.id">
              <TableCell class="whitespace-nowrap">
                <p class="text-sm font-medium">{{ meal.dayLabel }}</p>
                <p class="text-xs text-muted-foreground">
                  {{ meal.mealLabel }}<template v-if="meal.dayDate"> · {{ formatShortDate(meal.dayDate) }}</template>
                </p>
              </TableCell>
              <TableCell class="min-w-32">
                <p class="font-medium">{{ meal.title }}</p>
              </TableCell>
              <TableCell class="whitespace-nowrap text-right font-medium tabular-nums">
                {{ formatEuros(meal.amountCents) }}
              </TableCell>
              <TableCell class="whitespace-nowrap">
                <div class="flex items-center gap-1.5">
                  <Avatar class="size-6">
                    <AvatarFallback
                      :style="{ backgroundColor: membersById.get(meal.memberId)?.color, color: textColorFor(membersById.get(meal.memberId)?.color ?? '') }"
                      class="text-[9px] font-semibold"
                    >
                      {{ initials(memberName(meal.memberId)) }}
                    </AvatarFallback>
                  </Avatar>
                  <span class="text-sm">{{ memberName(meal.memberId) }}</span>
                </div>
              </TableCell>
              <TableCell>
                <div class="flex max-w-md flex-wrap gap-1">
                  <Badge
                    v-for="share in meal.shares"
                    :key="share.memberId"
                    variant="outline"
                    class="font-normal"
                  >
                    {{ sharesLabel(meal.shares, share.memberId) }}
                  </Badge>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        </div>
      </template>
    </section>

    <section class="christmas-card mt-4 overflow-hidden">
      <div class="flex items-center justify-between gap-2 border-b border-border/60 px-4 py-3">
        <h2 class="font-heading text-xl font-semibold">Détail des dépenses</h2>
        <Badge variant="outline">{{ expenses.length }}</Badge>
      </div>
      <div
        v-if="recap.hasHiddenGifts"
        class="flex items-start gap-3 border-b border-gold/30 bg-accent/40 px-4 py-3 text-sm"
      >
        <EyeOffIcon class="mt-0.5 size-4 shrink-0 text-gold" />
        <p class="text-muted-foreground">
          Certains cadeaux sont masqués pour préserver la surprise. Les soldes, totaux et règlements
          restent globaux et incluent ces cadeaux.
        </p>
      </div>
      <div v-if="expenses.length === 0" class="px-4 py-10 text-center text-sm text-muted-foreground">
        Aucune dépense visible pour le moment.
      </div>
      <template v-else>
        <div class="divide-y divide-border/60 md:hidden">
          <article v-for="expense in expenses" :key="`mobile-expense-${expense.id}`" class="grid gap-2 p-4">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-1.5">
                  <Badge :variant="expense.kind === 'gift' ? 'default' : 'secondary'">
                    {{ expense.kind === 'gift' ? 'Cadeau' : 'Frais' }}
                  </Badge>
                  <span class="text-xs text-muted-foreground">{{ formatShortDate(expense.spentOn) }}</span>
                </div>
                <p class="mt-1 break-words font-medium">{{ expense.title }}</p>
                <p v-if="expense.kind === 'gift' && recipientLabel(expense)" class="text-xs text-muted-foreground">
                  Pour {{ recipientLabel(expense) }}
                </p>
                <p v-else-if="expense.kind === 'extra' && expense.category" class="text-xs text-muted-foreground">
                  {{ categoryLabel[expense.category] }}
                </p>
              </div>
              <p class="shrink-0 font-medium tabular-nums">{{ formatEuros(expense.amountCents) }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
              <span class="shrink-0">Payé par</span>
              <span
                v-for="contribution in payerContributions(expense)"
                :key="`mobile-payer-${expense.id}-${contribution.memberId}`"
                class="inline-flex items-center gap-1 text-foreground"
              >
                <Avatar class="size-5">
                  <AvatarFallback
                    :style="{ backgroundColor: membersById.get(contribution.memberId)?.color, color: textColorFor(membersById.get(contribution.memberId)?.color ?? '') }"
                    class="text-[8px] font-semibold"
                  >
                    {{ initials(membersById.get(contribution.memberId)?.name ?? '?') }}
                  </AvatarFallback>
                </Avatar>
                {{ memberName(contribution.memberId) }}
                <span class="tabular-nums text-muted-foreground">{{ formatEuros(contribution.paidCents) }}</span>
              </span>
            </div>
            <div class="flex flex-wrap gap-1">
              <Badge v-for="share in expense.shares" :key="share.memberId" variant="outline" class="font-normal">
                {{ sharesLabel(expense.shares, share.memberId) }}
              </Badge>
            </div>
          </article>
        </div>
        <div class="hidden overflow-x-auto md:block">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Date</TableHead>
              <TableHead>Type</TableHead>
              <TableHead>Dépense</TableHead>
              <TableHead class="text-right">Montant</TableHead>
              <TableHead>Payeur</TableHead>
              <TableHead>Répartition</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="expense in expenses" :key="expense.id">
              <TableCell class="whitespace-nowrap text-muted-foreground">{{ formatShortDate(expense.spentOn) }}</TableCell>
              <TableCell>
                <Badge :variant="expense.kind === 'gift' ? 'default' : 'secondary'">
                  {{ expense.kind === 'gift' ? 'Cadeau' : 'Frais' }}
                </Badge>
              </TableCell>
              <TableCell class="min-w-40">
                <p class="font-medium">{{ expense.title }}</p>
                <p v-if="expense.kind === 'gift' && recipientLabel(expense)" class="text-xs text-muted-foreground">
                  Pour {{ recipientLabel(expense) }}
                </p>
                <p v-else-if="expense.kind === 'extra' && expense.category" class="text-xs text-muted-foreground">
                  {{ categoryLabel[expense.category] }}
                </p>
              </TableCell>
              <TableCell class="whitespace-nowrap text-right font-medium tabular-nums">
                {{ formatEuros(expense.amountCents) }}
              </TableCell>
              <TableCell class="whitespace-nowrap">
                <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <div
                    v-for="contribution in payerContributions(expense)"
                    :key="contribution.memberId"
                    class="flex items-center gap-1"
                  >
                    <Avatar class="size-6">
                      <AvatarFallback
                        :style="{ backgroundColor: membersById.get(contribution.memberId)?.color, color: textColorFor(membersById.get(contribution.memberId)?.color ?? '') }"
                        class="text-[9px] font-semibold"
                      >
                        {{ initials(membersById.get(contribution.memberId)?.name ?? '?') }}
                      </AvatarFallback>
                    </Avatar>
                    <span class="text-sm">{{ memberName(contribution.memberId) }}</span>
                    <span class="text-xs tabular-nums text-muted-foreground">{{ formatEuros(contribution.paidCents) }}</span>
                  </div>
                </div>
              </TableCell>
              <TableCell>
                <div class="flex max-w-md flex-wrap gap-1">
                  <Badge
                    v-for="share in expense.shares"
                    :key="share.memberId"
                    variant="outline"
                    class="font-normal"
                  >
                    {{ sharesLabel(expense.shares, share.memberId) }}
                  </Badge>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        </div>
      </template>
    </section>
  </template>

  <PaymentDialog
    v-model:open="paymentOpen"
    :balances="balances"
    :preset="paymentPreset"
    @saved="onPaymentSaved"
    @stale="onPaymentStale"
  />
</template>
