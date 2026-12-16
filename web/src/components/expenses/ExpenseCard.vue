<script setup lang="ts">
import { computed } from 'vue'
import {
  ExternalLinkIcon,
  EyeOffIcon,
  GiftIcon,
  PencilIcon,
  ReceiptTextIcon,
  Trash2Icon,
} from '@lucide/vue'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { formatEuros, formatShortDate, initials, textColorFor } from '@/lib/format'
import type { Expense, Member } from '@/lib/types'

const props = defineProps<{
  expense: Expense
  members: Member[]
  kind: 'gift' | 'extra'
}>()

const emit = defineEmits<{
  edit: [expense: Expense]
  remove: [expense: Expense]
}>()

const memberById = computed(() => new Map(props.members.map((member) => [member.id, member])))
const payers = computed(() => {
  const contributions = props.expense.payerContributions?.length
    ? props.expense.payerContributions
    : [{ memberId: props.expense.payerId, paidCents: props.expense.amountCents }]
  return contributions.map((contribution) => ({
    ...contribution,
    member: memberById.value.get(contribution.memberId),
  }))
})
const recipientNames = computed(() => {
  const recipientIDs = props.expense.recipientMemberIds?.length
    ? props.expense.recipientMemberIds
    : props.expense.recipientMemberId
      ? [props.expense.recipientMemberId]
      : []
  if (recipientIDs.length > 0) {
    return recipientIDs
      .map((id) => memberById.value.get(id)?.name ?? 'Membre inconnu')
      .sort((a, b) => a.localeCompare(b, 'fr', { sensitivity: 'base' }))
  }
  return props.expense.recipientName ? [props.expense.recipientName] : []
})
const recipient = computed(() => recipientNames.value.join(', '))
const participants = computed(() =>
  props.expense.shares
    .map((share) => ({
      ...share,
      member: memberById.value.get(share.memberId),
    }))
    .filter((entry) => Boolean(entry.member)),
)
const visibleParticipants = computed(() => participants.value.slice(0, 4))
const extraParticipants = computed(() => Math.max(0, participants.value.length - 4))

const autoHiddenRecipientIds = computed(() => {
  const recipientIDs = props.expense.recipientMemberIds?.length
    ? props.expense.recipientMemberIds
    : props.expense.recipientMemberId
      ? [props.expense.recipientMemberId]
      : []
  const payerIDs = props.expense.payerIds?.length ? props.expense.payerIds : [props.expense.payerId]
  const involved = new Set([
    ...payerIDs,
    ...props.expense.shares.map((share) => share.memberId),
  ])
  return recipientIDs.filter((id) => !involved.has(id))
})
const hiddenIds = computed(() => [...new Set([
  ...(props.expense.hiddenFromMemberIds ?? []),
  ...autoHiddenRecipientIds.value,
])])
const hiddenCount = computed(() => hiddenIds.value.length)
const hiddenNames = computed(() =>
  hiddenIds.value
    .map((id) => memberById.value.get(id)?.name ?? 'Membre inconnu')
    .join(', '),
)
const isSurprise = computed(
  () => autoHiddenRecipientIds.value.length > 0,
)

const categoryLabel: Record<string, string> = {
  deco: 'Décoration',
  transport: 'Transport',
  drinks: 'Boissons',
  packaging: 'Emballage',
  other: 'Autre',
}
</script>

<template>
  <article class="christmas-card flex min-w-0 flex-col gap-3 p-3 transition-shadow hover:shadow-md sm:p-4">
    <div class="flex items-start gap-3">
      <span
        class="grid size-10 shrink-0 place-items-center rounded-xl"
        :class="kind === 'gift' ? 'bg-primary/10 text-primary' : 'bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary'"
      >
        <GiftIcon v-if="kind === 'gift'" class="size-5" />
        <ReceiptTextIcon v-else class="size-5" />
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex items-start justify-between gap-2">
          <h3 class="line-clamp-2 break-words font-medium leading-tight">{{ expense.title }}</h3>
          <p class="shrink-0 font-heading text-lg font-semibold tabular-nums sm:text-xl">{{ formatEuros(expense.amountCents) }}</p>
        </div>
        <div class="mt-1 flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
          <span>{{ formatShortDate(expense.spentOn) }}</span>
          <template v-if="kind === 'gift' && hiddenCount > 0">
            <span aria-hidden="true">·</span>
            <Badge variant="outline" class="h-5 gap-1" :title="`Masqué à ${hiddenNames}`">
              <EyeOffIcon class="size-3" />
              {{ isSurprise ? 'Surprise' : `Masqué à ${hiddenCount}` }}
            </Badge>
          </template>
          <template v-else-if="kind === 'extra'">
            <span aria-hidden="true">·</span>
            <Badge variant="outline" class="h-5">{{ categoryLabel[expense.category ?? 'other'] }}</Badge>
          </template>
        </div>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
      <span v-if="kind === 'gift'" class="inline-flex min-w-0 items-center gap-1.5 text-muted-foreground">
        <span class="text-xs uppercase tracking-wide">Pour</span>
        <span class="break-words font-medium text-foreground">{{ recipient || 'Non précisé' }}</span>
      </span>
      <span class="inline-flex min-w-0 items-start gap-1.5 text-muted-foreground">
        <span class="text-xs uppercase tracking-wide">Payé par</span>
        <template v-if="payers.length > 0">
          <div class="flex -space-x-1.5">
            <Avatar
              v-for="payer in payers"
              :key="payer.memberId"
              class="size-5 ring-2 ring-card"
              :title="`${payer.member?.name ?? 'Membre inconnu'} : ${formatEuros(payer.paidCents)}`"
            >
              <AvatarFallback
                :style="{ backgroundColor: payer.member?.color, color: textColorFor(payer.member?.color ?? '') }"
                class="text-[9px] font-semibold"
              >
                {{ initials(payer.member?.name ?? '?') }}
              </AvatarFallback>
            </Avatar>
          </div>
          <span class="break-words font-medium text-foreground">
            {{ payers.map((entry) => `${entry.member?.name ?? 'Membre inconnu'} (${formatEuros(entry.paidCents)})`).join(' + ') }}
          </span>
        </template>
        <span v-else>—</span>
      </span>
    </div>

    <div class="flex items-center justify-between gap-2">
      <div class="flex min-w-0 items-center gap-1.5">
        <div class="flex -space-x-2">
          <Avatar
            v-for="entry in visibleParticipants"
            :key="entry.memberId"
            class="size-7 ring-2 ring-card"
            :title="`${entry.member?.name} : ${formatEuros(entry.shareCents)}`"
          >
            <AvatarFallback
              :style="{ backgroundColor: entry.member?.color, color: textColorFor(entry.member?.color ?? '') }"
              class="text-[10px] font-semibold"
            >
              {{ initials(entry.member?.name ?? '?') }}
            </AvatarFallback>
          </Avatar>
          <span
            v-if="extraParticipants > 0"
            class="grid size-7 place-items-center rounded-full bg-muted text-[10px] font-medium text-muted-foreground ring-2 ring-card"
          >
            +{{ extraParticipants }}
          </span>
        </div>
        <span class="truncate text-xs text-muted-foreground">
          {{ participants.length }} participant{{ participants.length > 1 ? 's' : '' }}
        </span>
      </div>

      <div class="flex items-center gap-0.5 sm:gap-1">
        <Button
          v-if="expense.url"
          variant="ghost"
          size="icon-sm"
          as="a"
          :href="expense.url"
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Ouvrir le lien"
        >
          <ExternalLinkIcon class="size-4" />
        </Button>
        <Button variant="ghost" size="icon-sm" aria-label="Modifier" @click="emit('edit', expense)">
          <PencilIcon class="size-4" />
        </Button>
        <Button
          variant="ghost"
          size="icon-sm"
          class="text-destructive hover:text-destructive"
          aria-label="Supprimer"
          @click="emit('remove', expense)"
        >
          <Trash2Icon class="size-4" />
        </Button>
      </div>
    </div>

    <p v-if="expense.notes" class="line-clamp-2 text-xs text-muted-foreground">{{ expense.notes }}</p>
  </article>
</template>
