<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { AlertCircleIcon, CheckIcon, EyeOffIcon, GiftIcon, ReceiptTextIcon, UsersIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import { Textarea } from '@/components/ui/textarea'
import { ApiError, api } from '@/lib/api'
import { formatEuros, initials, textColorFor, todayISO } from '@/lib/format'
import {
  formatCentsForInput,
  parseEuroToCents,
  sameShares,
  splitEqually,
  sumShares,
} from '@/lib/money'
import type {
  Expense,
  ExpenseCategory,
  ExpensePayload,
  Member,
  Share,
  SplitMode,
} from '@/lib/types'
import { useSessionStore } from '@/stores/session'

interface ExpensePreset {
  title: string
  url?: string
  recipientMemberId?: number | null
  recipientName?: string
  hiddenFromMemberIds?: number[]
}

const props = defineProps<{
  open: boolean
  kind: 'gift' | 'extra'
  members: Member[]
  expense?: Expense | null
  preset?: ExpensePreset | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: [expense: Expense]
}>()

const session = useSessionStore()

interface FormState {
  title: string
  amount: string
  payerId: number | null
  spentOn: string
  notes: string
  url: string
  category: ExpenseCategory
  recipientMode: 'member' | 'text'
  recipientMemberId: number | null
  recipientName: string
  splitMode: SplitMode
  participantIds: number[]
  customShares: Record<number, string>
  visibilityMode: 'all' | 'hidden'
  hiddenMemberIds: number[]
}

const form = reactive<FormState>({
  title: '',
  amount: '',
  payerId: null,
  spentOn: todayISO(),
  notes: '',
  url: '',
  category: 'other',
  recipientMode: 'member',
  recipientMemberId: null,
  recipientName: '',
  splitMode: 'equal',
  participantIds: [],
  customShares: {},
  visibilityMode: 'all',
  hiddenMemberIds: [],
})

const saving = ref(false)
const formError = ref<string | null>(null)

const isOpen = computed({
  get: () => props.open,
  set: (value: boolean) => emit('update:open', value),
})
const isGift = computed(() => props.kind === 'gift')
const editing = computed(() => Boolean(props.expense))
const activeMembers = computed(() => props.members.filter((member) => member.active))
const currentMemberId = computed(() => session.member?.id ?? 0)
const involvedMemberIds = computed(() => {
  const ids = new Set<number>()
  if (form.payerId) ids.add(form.payerId)
  for (const id of form.participantIds) ids.add(id)
  return ids
})
const amountCents = computed(() => parseEuroToCents(form.amount) ?? 0)

function canHideMember(memberId: number): boolean {
  return memberId !== currentMemberId.value && !involvedMemberIds.value.has(memberId)
}

const payerOptions = computed(() => {
  const list = [...activeMembers.value]
  if (form.payerId && !list.some((member) => member.id === form.payerId)) {
    const current = props.members.find((member) => member.id === form.payerId)
    if (current) list.unshift(current)
  }
  return list
})

const recipientOptions = computed(() => {
  const list = [...activeMembers.value]
  if (
    form.recipientMemberId &&
    !list.some((member) => member.id === form.recipientMemberId)
  ) {
    const current = props.members.find((member) => member.id === form.recipientMemberId)
    if (current) list.unshift(current)
  }
  return list
})

const selectableMembers = computed(() => {
  return props.members.filter(
    (member) => member.active || form.participantIds.includes(member.id),
  )
})

const equalShares = computed<Share[]>(() =>
  splitEqually(amountCents.value, form.participantIds, form.payerId ?? 0),
)

const customShareList = computed<Share[]>(() =>
  form.participantIds.map((memberId) => ({
    memberId,
    shareCents: parseEuroToCents(form.customShares[memberId] ?? '') ?? 0,
  })),
)

const effectiveShares = computed<Share[]>(() =>
  form.splitMode === 'equal' ? equalShares.value : customShareList.value,
)

const effectiveTotal = computed(() => sumShares(effectiveShares.value))
const customTotal = computed(() => sumShares(customShareList.value))

const splitValid = computed(() => {
  if (form.participantIds.length === 0) return false
  if (form.splitMode === 'equal') {
    return equalShares.value.length === form.participantIds.length
  }
  return (
    customShareList.value.length > 0 &&
    customTotal.value === amountCents.value &&
    customShareList.value.some((share) => share.shareCents > 0)
  )
})

const recipientValid = computed(() => {
  if (!isGift.value) return true
  if (form.recipientMode === 'member') return Boolean(form.recipientMemberId)
  return form.recipientName.trim().length > 0
})

const validationMessage = computed<string | null>(() => {
  if (!form.title.trim()) return 'Le titre est obligatoire.'
  if (amountCents.value <= 0) return 'Saisissez un montant valide (ex. 24,99).'
  if (!form.payerId) return 'Sélectionnez le payeur.'
  if (!form.spentOn) return 'La date est obligatoire.'
  if (isGift.value && !recipientValid.value) return 'Choisissez le destinataire du cadeau.'
  if (isGift.value && form.url.trim() && !/^https?:\/\/\S+$/i.test(form.url.trim())) {
    return "L'URL doit commencer par http:// ou https://."
  }
  if (
    isGift.value &&
    form.visibilityMode === 'hidden' &&
    form.hiddenMemberIds.some((id) => !canHideMember(id))
  ) {
    return 'Le payeur, les participants et vous-même ne pouvez pas être masqués.'
  }
  if (form.participantIds.length === 0) return 'Sélectionnez au moins un participant.'
  if (form.splitMode === 'equal' && splitValid.value === false) {
    return 'Le montant est trop petit pour être réparti entre tous les participants.'
  }
  if (form.splitMode === 'custom') {
    const remaining = amountCents.value - customTotal.value
    if (!splitValid.value) {
      if (remaining > 0) return `Il reste ${formatEuros(remaining)} à répartir.`
      if (remaining < 0) return `La répartition dépasse de ${formatEuros(-remaining)}.`
      return 'La répartition est invalide.'
    }
  }
  return null
})

const canSubmit = computed(() => !saving.value && validationMessage.value === null)

watch(
  () => [props.open, props.expense] as const,
  ([open]) => {
    if (open) resetForm()
  },
)

watch(involvedMemberIds, (ids) => {
  if (form.hiddenMemberIds.some((id) => ids.has(id) || id === currentMemberId.value)) {
    form.hiddenMemberIds = form.hiddenMemberIds.filter(
      (id) => !ids.has(id) && id !== currentMemberId.value,
    )
  }
})

function resetForm() {
  const defaultPayer =
    session.member && props.members.some((member) => member.id === session.member?.id && member.active)
      ? session.member.id
      : (activeMembers.value[0]?.id ?? null)

  form.title = ''
  form.amount = ''
  form.payerId = defaultPayer
  form.spentOn = todayISO()
  form.notes = ''
  form.url = ''
  form.category = 'other'
  form.recipientMode = 'member'
  form.recipientMemberId = null
  form.recipientName = ''
  form.splitMode = 'equal'
  form.participantIds = defaultPayer ? [defaultPayer] : []
  form.customShares = {}
  form.visibilityMode = 'all'
  form.hiddenMemberIds = []
  formError.value = null

  const expense = props.expense
  if (!expense) {
    applyPreset()
    return
  }

  form.title = expense.title
  form.amount = formatCentsForInput(expense.amountCents)
  form.payerId = expense.payerId
  form.spentOn = expense.spentOn
  form.notes = expense.notes ?? ''
  form.url = expense.url ?? ''
  form.category = expense.category ?? 'other'
  form.recipientMode = expense.recipientMemberId ? 'member' : 'text'
  form.recipientMemberId = expense.recipientMemberId ?? null
  form.recipientName = expense.recipientName ?? ''
  form.participantIds = expense.shares.map((share) => share.memberId)
  form.customShares = Object.fromEntries(
    expense.shares.map((share) => [share.memberId, formatCentsForInput(share.shareCents)]),
  )
  const involved = new Set<number>([expense.payerId, ...form.participantIds])
  form.hiddenMemberIds = (expense.hiddenFromMemberIds ?? []).filter(
    (id) => id !== currentMemberId.value && !involved.has(id),
  )
  form.visibilityMode = form.hiddenMemberIds.length > 0 ? 'hidden' : 'all'

  const equal = splitEqually(expense.amountCents, form.participantIds, expense.payerId)
  form.splitMode = sameShares(equal, expense.shares) ? 'equal' : 'custom'
}

function applyPreset() {
  const preset = props.preset
  if (!preset) return

  form.title = preset.title
  form.url = preset.url ?? ''
  if (preset.recipientMemberId) {
    form.recipientMode = 'member'
    form.recipientMemberId = preset.recipientMemberId
  } else if (preset.recipientName) {
    form.recipientMode = 'text'
    form.recipientName = preset.recipientName
  }
  if (preset.hiddenFromMemberIds?.length) {
    form.hiddenMemberIds = preset.hiddenFromMemberIds.filter(
      (id) => id !== currentMemberId.value,
    )
    form.visibilityMode = form.hiddenMemberIds.length > 0 ? 'hidden' : 'all'
  }
}

function toggleParticipant(memberId: number) {
  if (form.participantIds.includes(memberId)) {
    form.participantIds = form.participantIds.filter((id) => id !== memberId)
    delete form.customShares[memberId]
  } else {
    form.participantIds = [...form.participantIds, memberId]
    form.hiddenMemberIds = form.hiddenMemberIds.filter((id) => id !== memberId)
    if (form.splitMode === 'custom') {
      form.customShares[memberId] = formatCentsForInput(0)
    }
  }
}

function selectAllParticipants() {
  const ids = activeMembers.value.map((member) => member.id)
  form.participantIds = ids
  const selected = new Set(ids)
  form.hiddenMemberIds = form.hiddenMemberIds.filter((id) => !selected.has(id))
  if (form.splitMode === 'custom') {
    for (const id of ids) {
      if (form.customShares[id] === undefined) form.customShares[id] = formatCentsForInput(0)
    }
  }
}

function clearParticipants() {
  form.participantIds = []
  form.customShares = {}
}

function setVisibilityMode(mode: 'all' | 'hidden') {
  form.visibilityMode = mode
}

function toggleHiddenMember(memberId: number) {
  if (!canHideMember(memberId)) return
  if (form.hiddenMemberIds.includes(memberId)) {
    form.hiddenMemberIds = form.hiddenMemberIds.filter((id) => id !== memberId)
  } else {
    form.hiddenMemberIds = [...form.hiddenMemberIds, memberId]
  }
}

function setSplitMode(mode: SplitMode) {
  if (mode === form.splitMode) return
  if (mode === 'custom') {
    const equal = splitEqually(amountCents.value, form.participantIds, form.payerId ?? 0)
    for (const memberId of form.participantIds) {
      const share = equal.find((entry) => entry.memberId === memberId)
      form.customShares[memberId] = formatCentsForInput(share?.shareCents ?? 0)
    }
  }
  form.splitMode = mode
}

function memberLabel(memberId: number): string {
  return props.members.find((member) => member.id === memberId)?.name ?? 'Membre inconnu'
}

function memberColor(memberId: number): string {
  return props.members.find((member) => member.id === memberId)?.color ?? '#9E1B32'
}

async function submit() {
  formError.value = null
  if (!canSubmit.value) {
    formError.value = validationMessage.value
    return
  }
  const payerId = form.payerId
  if (!payerId) return

  const payload: ExpensePayload = {
    title: form.title.trim(),
    amountCents: amountCents.value,
    payerId,
    spentOn: form.spentOn,
    notes: form.notes.trim(),
    split:
      form.splitMode === 'equal'
        ? { mode: 'equal', memberIds: [...form.participantIds] }
        : { mode: 'custom', shares: customShareList.value.map((share) => ({ ...share })) },
  }
  if (isGift.value) {
    payload.url = form.url.trim()
    if (form.recipientMode === 'member') {
      payload.recipientMemberId = form.recipientMemberId
    } else {
      payload.recipientName = form.recipientName.trim()
    }
    if (form.visibilityMode === 'hidden' && form.hiddenMemberIds.length > 0) {
      payload.hiddenFromMemberIds = [...form.hiddenMemberIds]
    }
  } else {
    payload.category = form.category
  }

  saving.value = true
  try {
    const endpoint = isGift.value ? '/gifts' : '/expenses'
    const saved =
      editing.value && props.expense
        ? await api.patch<Expense>(`${endpoint}/${props.expense.id}`, payload)
        : await api.post<Expense>(endpoint, payload)
    toast.success(editing.value ? 'Dépense mise à jour.' : isGift.value ? 'Cadeau ajouté.' : 'Frais ajouté.')
    emit('saved', saved)
    isOpen.value = false
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      window.location.assign(`/auth/login?redirect=${encodeURIComponent(location.pathname)}`)
      return
    }
    const message = err instanceof Error ? err.message : 'Impossible d’enregistrer la dépense.'
    formError.value = message
    toast.error(message)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent class="max-h-[92vh] overflow-y-auto sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          <component :is="isGift ? GiftIcon : ReceiptTextIcon" class="size-5 text-primary" />
          {{ editing ? (isGift ? 'Modifier le cadeau' : 'Modifier le frais') : isGift ? 'Ajouter un cadeau' : 'Ajouter un frais' }}
        </DialogTitle>
        <DialogDescription>
          {{ isGift
            ? 'Renseignez le cadeau, son destinataire et les personnes qui participent au financement.'
            : 'Renseignez l’achat, sa catégorie et les personnes qui participent au financement.' }}
        </DialogDescription>
      </DialogHeader>

      <form class="grid gap-5" @submit.prevent="submit">
        <div class="grid gap-2">
          <Label for="expense-title">Titre</Label>
          <Input id="expense-title" v-model="form.title" maxlength="120" placeholder="Coffret thé, sapin, dinde…" />
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <div class="grid gap-2">
            <Label for="expense-amount">Montant (€)</Label>
            <Input
              id="expense-amount"
              v-model="form.amount"
              inputmode="decimal"
              placeholder="0,00"
              autocomplete="off"
            />
          </div>
          <div class="grid gap-2">
            <Label for="expense-date">Date</Label>
            <Input id="expense-date" v-model="form.spentOn" type="date" />
          </div>
        </div>

        <div class="grid gap-4" :class="isGift ? '' : 'sm:grid-cols-2'">
          <div class="grid gap-2">
            <Label>Payeur</Label>
            <Select v-model="form.payerId">
              <SelectTrigger class="w-full">
                <SelectValue placeholder="Choisir le payeur" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="member in payerOptions" :key="member.id" :value="member.id">
                  {{ member.name }}<span v-if="!member.active"> (archivé)</span>
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div v-if="!isGift" class="grid gap-2">
            <Label>Catégorie</Label>
            <Select v-model="form.category">
              <SelectTrigger class="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="deco">Décoration</SelectItem>
                <SelectItem value="transport">Transport</SelectItem>
                <SelectItem value="drinks">Boissons</SelectItem>
                <SelectItem value="packaging">Emballage</SelectItem>
                <SelectItem value="other">Autre</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        <template v-if="isGift">
          <div class="grid gap-2">
            <Label>Destinataire</Label>
            <div class="flex gap-2">
              <Button
                type="button"
                size="sm"
                :variant="form.recipientMode === 'member' ? 'default' : 'outline'"
                @click="form.recipientMode = 'member'"
              >
                <UsersIcon class="size-3.5" />
                Un membre
              </Button>
              <Button
                type="button"
                size="sm"
                :variant="form.recipientMode === 'text' ? 'default' : 'outline'"
                @click="form.recipientMode = 'text'"
              >
                <GiftIcon class="size-3.5" />
                Texte libre
              </Button>
            </div>
            <Select v-if="form.recipientMode === 'member'" v-model="form.recipientMemberId">
              <SelectTrigger class="w-full">
                <SelectValue placeholder="Choisir le destinataire" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="member in recipientOptions" :key="member.id" :value="member.id">
                  {{ member.name }}<span v-if="!member.active"> (archivé)</span>
                </SelectItem>
              </SelectContent>
            </Select>
            <Input
              v-else
              v-model="form.recipientName"
              maxlength="120"
              placeholder="Mamie, les voisins…"
            />
          </div>

          <div class="grid gap-2">
            <Label for="expense-url">Lien (optionnel)</Label>
            <Input id="expense-url" v-model="form.url" maxlength="500" placeholder="https://…" />
          </div>

          <div class="grid gap-2">
            <Label>Confidentialité</Label>
            <div class="flex flex-wrap gap-2">
              <Button
                type="button"
                size="sm"
                :variant="form.visibilityMode === 'all' ? 'default' : 'outline'"
                @click="setVisibilityMode('all')"
              >
                <UsersIcon class="size-3.5" />
                Toute la famille
              </Button>
              <Button
                type="button"
                size="sm"
                :variant="form.visibilityMode === 'hidden' ? 'default' : 'outline'"
                @click="setVisibilityMode('hidden')"
              >
                <EyeOffIcon class="size-3.5" />
                Masquer à…
              </Button>
            </div>
            <p class="text-xs text-muted-foreground">
              Le destinataire peut être masqué pour préserver la surprise. Le payeur, les participants
              et vous-même voyez toujours le cadeau.
            </p>

            <div
              v-if="form.visibilityMode === 'hidden'"
              class="grid max-h-44 gap-1.5 overflow-y-auto rounded-lg border border-border/70 bg-background/60 p-2 sm:grid-cols-2"
            >
              <label
                v-for="member in members"
                :key="member.id"
                class="flex items-center gap-2 rounded-lg px-2 py-1.5 transition-colors"
                :class="canHideMember(member.id) ? 'cursor-pointer hover:bg-muted/60' : 'cursor-not-allowed opacity-55'"
              >
                <Checkbox
                  :model-value="form.hiddenMemberIds.includes(member.id)"
                  :disabled="!canHideMember(member.id)"
                  @update:model-value="toggleHiddenMember(member.id)"
                />
                <Avatar class="size-6">
                  <AvatarFallback
                    :style="{ backgroundColor: member.color, color: textColorFor(member.color) }"
                    class="text-[10px] font-semibold"
                  >
                    {{ initials(member.name) }}
                  </AvatarFallback>
                </Avatar>
                <span class="min-w-0 flex-1 truncate text-sm">{{ member.name }}</span>
                <Badge v-if="member.id === currentMemberId" variant="outline" class="text-[10px]">Vous</Badge>
                <Badge v-else-if="involvedMemberIds.has(member.id)" variant="outline" class="text-[10px]">Participant</Badge>
                <Badge v-else-if="!member.active" variant="outline" class="text-[10px]">Archivé</Badge>
              </label>
            </div>
          </div>
        </template>

        <div class="grid gap-2">
          <Label for="expense-notes">Notes (optionnel)</Label>
          <Textarea id="expense-notes" v-model="form.notes" maxlength="2000" rows="2" placeholder="Taille, couleur, boutique, idée de dernière minute…" />
        </div>

        <Separator />

        <section class="grid gap-3 rounded-xl border border-border/70 bg-muted/30 p-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p class="text-sm font-medium">Répartition</p>
              <p class="text-xs text-muted-foreground">
                Qui participe au financement de cette dépense ?
              </p>
            </div>
            <div class="flex gap-2">
              <Button
                type="button"
                size="xs"
                variant="outline"
                @click="selectAllParticipants"
              >
                Tout
              </Button>
              <Button type="button" size="xs" variant="outline" @click="clearParticipants">
                Aucun
              </Button>
            </div>
          </div>

          <div class="grid max-h-44 gap-2 overflow-y-auto pr-1 sm:grid-cols-2">
            <label
              v-for="member in selectableMembers"
              :key="member.id"
              class="flex cursor-pointer items-center gap-2 rounded-lg border border-transparent px-2 py-1.5 transition-colors hover:bg-background"
            >
              <Checkbox
                :model-value="form.participantIds.includes(member.id)"
                @update:model-value="toggleParticipant(member.id)"
              />
              <Avatar class="size-6">
                <AvatarFallback
                  :style="{ backgroundColor: member.color, color: textColorFor(member.color) }"
                  class="text-[10px] font-semibold"
                >
                  {{ initials(member.name) }}
                </AvatarFallback>
              </Avatar>
              <span class="min-w-0 flex-1 truncate text-sm">{{ member.name }}</span>
              <Badge v-if="!member.active" variant="outline" class="text-[10px]">Archivé</Badge>
            </label>
          </div>

          <div class="flex items-center justify-between gap-2">
            <div class="flex gap-1 rounded-lg bg-background p-1 ring-1 ring-border/60">
              <Button
                type="button"
                size="xs"
                :variant="form.splitMode === 'equal' ? 'default' : 'ghost'"
                @click="setSplitMode('equal')"
              >
                Égale
              </Button>
              <Button
                type="button"
                size="xs"
                :variant="form.splitMode === 'custom' ? 'default' : 'ghost'"
                @click="setSplitMode('custom')"
              >
                Personnalisée
              </Button>
            </div>
            <Badge :variant="splitValid ? 'secondary' : 'destructive'">
              {{ formatEuros(effectiveTotal) }} / {{ formatEuros(amountCents) }}
            </Badge>
          </div>

          <div v-if="effectiveShares.length === 0" class="text-sm text-muted-foreground">
            Sélectionnez des participants et un montant valide pour voir la répartition.
          </div>

          <div v-else class="grid gap-1.5">
            <div
              v-for="share in effectiveShares"
              :key="share.memberId"
              class="flex items-center gap-2 rounded-lg bg-background/70 px-2.5 py-1.5"
            >
              <Avatar class="size-6">
                <AvatarFallback
                  :style="{ backgroundColor: memberColor(share.memberId), color: textColorFor(memberColor(share.memberId)) }"
                  class="text-[10px] font-semibold"
                >
                  {{ initials(memberLabel(share.memberId)) }}
                </AvatarFallback>
              </Avatar>
              <span class="min-w-0 flex-1 truncate text-sm">{{ memberLabel(share.memberId) }}</span>
              <span v-if="form.splitMode === 'equal'" class="text-sm font-medium tabular-nums">
                {{ formatEuros(share.shareCents) }}
              </span>
              <div v-else class="flex items-center gap-1">
                <Input
                  v-model="form.customShares[share.memberId]"
                  inputmode="decimal"
                  class="h-8 w-24 text-right tabular-nums"
                  aria-label="Part en euros"
                />
                <span class="text-xs text-muted-foreground">€</span>
              </div>
            </div>
            <div
              v-if="form.splitMode === 'custom' && customTotal !== amountCents"
              class="flex items-center gap-1.5 text-xs"
              :class="customTotal < amountCents ? 'text-amber-700 dark:text-amber-400' : 'text-destructive'"
            >
              <AlertCircleIcon class="size-3.5" />
              <span v-if="customTotal < amountCents">Reste à répartir : {{ formatEuros(amountCents - customTotal) }}</span>
              <span v-else>Dépassement : {{ formatEuros(customTotal - amountCents) }}</span>
            </div>
          </div>
        </section>

        <div
          v-if="formError"
          class="flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          <AlertCircleIcon class="mt-0.5 size-4 shrink-0" />
          {{ formError }}
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" @click="isOpen = false">Annuler</Button>
          <Button type="submit" :disabled="saving">
            <CheckIcon v-if="!saving" class="size-4" />
            {{ saving ? 'Enregistrement…' : editing ? 'Enregistrer' : 'Ajouter' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
