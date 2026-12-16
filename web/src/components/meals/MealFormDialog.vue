<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { AlertCircleIcon, CalendarDaysIcon, ListPlusIcon, UtensilsCrossedIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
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
import { Separator } from '@/components/ui/separator'
import { Textarea } from '@/components/ui/textarea'
import { ApiError, api } from '@/lib/api'
import { formatEuros, initials, textColorFor } from '@/lib/format'
import {
  formatCentsForInput,
  parseEuroToCents,
  sameShares,
  splitEqually,
  sumShares,
} from '@/lib/money'
import MemberCombobox from '@/components/common/MemberCombobox.vue'
import MemberMultiSelect from '@/components/common/MemberMultiSelect.vue'
import type {
  Meal,
  MealDay,
  MealItem,
  MealItemPayload,
  Member,
  Share,
  SplitMode,
} from '@/lib/types'

const props = defineProps<{
  open: boolean
  mode: 'day' | 'meal' | 'item'
  members: Member[]
  parentDayId?: number | null
  parentMealId?: number | null
  day?: MealDay | null
  meal?: Meal | null
  item?: MealItem | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: []
}>()

const form = reactive({
  label: '',
  date: '',
  time: '',
  title: '',
  memberId: null as number | null,
  note: '',
  amount: '',
  splitMode: 'equal' as SplitMode,
  participantIds: [] as number[],
  customShares: {} as Record<number, string>,
})
const saving = ref(false)
const formError = ref<string | null>(null)

const isOpen = computed({
  get: () => props.open,
  set: (value: boolean) => emit('update:open', value),
})
const editing = computed(() => {
  if (props.mode === 'day') return Boolean(props.day)
  if (props.mode === 'meal') return Boolean(props.meal)
  return Boolean(props.item)
})
const dialogTitle = computed(() => {
  if (props.mode === 'day') return editing.value ? 'Modifier le jour' : 'Ajouter un jour'
  if (props.mode === 'meal') return editing.value ? 'Modifier le repas' : 'Ajouter un repas'
  return editing.value ? 'Modifier le plat' : 'Ajouter un plat'
})
const dialogDescription = computed(() => {
  if (props.mode === 'day') return 'Un jour de fête : 24 décembre, 25 décembre, un brunch du 31…'
  if (props.mode === 'meal') return 'Un moment du jour : déjeuner, dîner, goûter…'
  return 'Un plat ou une boisson, avec la personne qui s’en occupe et, si besoin, son prix.'
})
const dialogIcon = computed(() => {
  if (props.mode === 'day') return CalendarDaysIcon
  if (props.mode === 'meal') return UtensilsCrossedIcon
  return ListPlusIcon
})

const memberOptions = computed(() => {
  const list = props.members.filter((member) => member.active)
  const currentID = props.item?.memberId
  if (currentID && !list.some((member) => member.id === currentID)) {
    const current = props.members.find((member) => member.id === currentID)
    if (current) list.unshift(current)
  }
  return list
})

const itemAmountRaw = computed(() => form.amount.trim())
const itemAmountInvalid = computed(
  () => itemAmountRaw.value !== '' && parseEuroToCents(itemAmountRaw.value) === null,
)
const itemPriceCents = computed(() => {
  if (itemAmountRaw.value === '') return 0
  return parseEuroToCents(itemAmountRaw.value) ?? 0
})
const equalShares = computed<Share[]>(() => {
  if (itemPriceCents.value <= 0) return []
  return splitEqually(itemPriceCents.value, form.participantIds, form.memberId ?? 0)
})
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
  if (form.participantIds.length === 0 || itemPriceCents.value <= 0) return false
  if (form.splitMode === 'equal') {
    return equalShares.value.length === form.participantIds.length
  }
  return (
    customShareList.value.length > 0 &&
    customTotal.value === itemPriceCents.value &&
    customShareList.value.some((share) => share.shareCents > 0)
  )
})

watch(
  () => [props.open, props.mode, props.day, props.meal, props.item] as const,
  ([open]) => {
    if (open) resetForm()
  },
)

function resetForm() {
  form.label = props.day?.label ?? props.meal?.label ?? ''
  form.date = props.day?.date ?? ''
  form.time = props.meal?.time ?? ''
  form.title = props.item?.title ?? ''
  form.memberId = props.item?.memberId ?? null
  form.note = props.item?.note ?? ''
  form.amount = props.item && props.item.amountCents > 0 ? formatCentsForInput(props.item.amountCents) : ''
  form.splitMode = 'equal'
  form.customShares = {}
  if (props.item && props.item.amountCents > 0 && (props.item.shares ?? []).length > 0) {
    form.participantIds = props.item.shares.map((share) => share.memberId)
    form.customShares = Object.fromEntries(
      props.item.shares.map((share) => [share.memberId, formatCentsForInput(share.shareCents)]),
    )
    const equal = splitEqually(
      props.item.amountCents,
      form.participantIds,
      props.item.memberId ?? 0,
    )
    form.splitMode = sameShares(equal, props.item.shares) ? 'equal' : 'custom'
  } else {
    form.participantIds = props.members.filter((member) => member.active).map((member) => member.id)
  }
  formError.value = null
}

function setParticipants(ids: number[]) {
  const next = [...ids]
  for (const id of form.participantIds) {
    if (!next.includes(id)) delete form.customShares[id]
  }
  if (form.splitMode === 'custom') {
    for (const id of next) {
      if (form.customShares[id] === undefined) form.customShares[id] = formatCentsForInput(0)
    }
  }
  form.participantIds = next
}

function selectAllParticipants() {
  setParticipants(
    props.members.filter((member) => member.active).map((member) => member.id),
  )
}

function clearParticipants() {
  form.participantIds = []
  form.customShares = {}
}

function setSplitMode(mode: SplitMode) {
  if (mode === form.splitMode) return
  if (mode === 'custom') {
    const equal = splitEqually(itemPriceCents.value, form.participantIds, form.memberId ?? 0)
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

function buildItemPayload(): MealItemPayload {
  const title = form.title.trim()
  if (!title) throw new Error('Le nom du plat est obligatoire.')
  if (itemAmountInvalid.value) throw new Error('Saisissez un prix valide (ex. 12,50).')
  const amountCents = itemPriceCents.value
  const memberId = form.memberId ?? null
  const payload: MealItemPayload = {
    title,
    memberId,
    note: form.note.trim(),
    amountCents,
    done: props.item?.done ?? false,
  }
  if (amountCents > 0) {
    if (!memberId) {
      throw new Error('Sélectionnez la personne qui s’occupe du plat pour indiquer un prix.')
    }
    if (form.participantIds.length === 0) {
      throw new Error('Sélectionnez au moins un participant au prix.')
    }
    if (form.splitMode === 'equal' && equalShares.value.length === 0) {
      throw new Error('Le prix est trop petit pour être réparti entre tous les participants.')
    }
    if (form.splitMode === 'custom' && !splitValid.value) {
      const remaining = amountCents - customTotal.value
      if (remaining > 0) throw new Error(`Il reste ${formatEuros(remaining)} à répartir.`)
      if (remaining < 0) throw new Error(`La répartition dépasse de ${formatEuros(-remaining)}.`)
      throw new Error('La répartition est invalide.')
    }
    payload.split =
      form.splitMode === 'equal'
        ? { mode: 'equal', memberIds: [...form.participantIds] }
        : { mode: 'custom', shares: customShareList.value.map((share) => ({ ...share })) }
  }
  return payload
}

async function submit() {
  formError.value = null
  saving.value = true
  try {
    if (props.mode === 'day') {
      const label = form.label.trim()
      if (!label) throw new Error('Le libellé du jour est obligatoire.')
      const payload = { label, date: form.date }
      if (editing.value && props.day) {
        await api.patch(`/meal-days/${props.day.id}`, payload)
      } else {
        await api.post('/meal-days', payload)
      }
      toast.success(editing.value ? 'Jour mis à jour.' : 'Jour ajouté.')
    } else if (props.mode === 'meal') {
      const label = form.label.trim()
      if (!label) throw new Error('Le libellé du repas est obligatoire.')
      const payload = { label, time: form.time }
      if (editing.value && props.meal) {
        await api.patch(`/meals/${props.meal.id}`, payload)
      } else if (props.parentDayId) {
        await api.post(`/meal-days/${props.parentDayId}/meals`, payload)
      } else {
        throw new Error('Jour introuvable.')
      }
      toast.success(editing.value ? 'Repas mis à jour.' : 'Repas ajouté.')
    } else {
      const payload = buildItemPayload()
      if (editing.value && props.item) {
        await api.patch(`/meal-items/${props.item.id}`, payload)
      } else if (props.parentMealId) {
        await api.post(`/meals/${props.parentMealId}/items`, payload)
      } else {
        throw new Error('Repas introuvable.')
      }
      toast.success(editing.value ? 'Plat mis à jour.' : 'Plat ajouté.')
    }
    emit('saved')
    isOpen.value = false
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      window.location.assign(`/auth/login?redirect=${encodeURIComponent(location.pathname)}`)
      return
    }
    const message = err instanceof Error ? err.message : 'Impossible d’enregistrer.'
    formError.value = message
    toast.error(message)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent class="max-h-[92vh] overflow-y-auto sm:max-w-lg">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          <component :is="dialogIcon" class="size-5 text-primary" />
          {{ dialogTitle }}
        </DialogTitle>
        <DialogDescription>{{ dialogDescription }}</DialogDescription>
      </DialogHeader>

      <form class="grid gap-4" @submit.prevent="submit">
        <template v-if="mode === 'day'">
          <div class="grid gap-2">
            <Label for="meal-day-label">Libellé</Label>
            <Input id="meal-day-label" v-model="form.label" maxlength="120" placeholder="Mardi 24 décembre" />
          </div>
          <div class="grid gap-2">
            <Label for="meal-day-date">Date (optionnel)</Label>
            <Input id="meal-day-date" v-model="form.date" type="date" />
          </div>
        </template>

        <template v-else-if="mode === 'meal'">
          <div class="grid gap-2">
            <Label for="meal-label">Repas</Label>
            <Input id="meal-label" v-model="form.label" maxlength="120" placeholder="Dîner, déjeuner, brunch…" />
          </div>
          <div class="grid gap-2">
            <Label for="meal-time">Heure (optionnel)</Label>
            <Input id="meal-time" v-model="form.time" type="time" />
          </div>
        </template>

        <template v-else>
          <div class="grid gap-2">
            <Label for="meal-item-title">Plat ou boisson</Label>
            <Input id="meal-item-title" v-model="form.title" maxlength="160" placeholder="Dinde, bûche, champagne…" />
          </div>
          <div class="grid items-start gap-4 sm:grid-cols-2">
            <div class="flex flex-col gap-2">
              <Label for="meal-item-price" class="min-h-4">Prix (optionnel)</Label>
              <Input
                id="meal-item-price"
                v-model="form.amount"
                class="w-full"
                inputmode="decimal"
                placeholder="0,00"
                autocomplete="off"
              />
              <p class="min-h-4 text-xs leading-4 text-muted-foreground">
                Laissez vide si le plat n’a pas de prix.
              </p>
            </div>
            <div class="flex flex-col gap-2">
              <Label for="meal-item-member" class="min-h-4">Qui s’en occupe ?</Label>
              <MemberCombobox
                id="meal-item-member"
                v-model="form.memberId"
                :members="memberOptions"
                allow-empty
                empty-label="Personne pour le moment"
                placeholder="Rechercher un membre…"
              />
              <p class="min-h-4 text-xs leading-4 text-muted-foreground">
                {{ itemPriceCents > 0 ? 'Cette personne avance le prix.' : 'La personne qui prépare ou apporte le plat.' }}
              </p>
            </div>
          </div>
          <div class="grid gap-2">
            <Label for="meal-item-note">Note (optionnel)</Label>
            <Textarea id="meal-item-note" v-model="form.note" maxlength="1000" rows="2" placeholder="Recette, quantité, allergie…" />
          </div>

          <template v-if="itemPriceCents > 0">
            <Separator />
            <section class="grid gap-3 rounded-xl border border-border/70 bg-muted/30 p-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <p class="text-sm font-medium">Répartition du prix</p>
                  <p class="text-xs text-muted-foreground">Qui participe au prix de ce plat ?</p>
                </div>
                <div class="flex gap-2">
                  <Button type="button" size="xs" variant="outline" @click="selectAllParticipants">
                    Tout
                  </Button>
                  <Button type="button" size="xs" variant="outline" @click="clearParticipants">
                    Aucun
                  </Button>
                </div>
              </div>

              <MemberMultiSelect
                :model-value="form.participantIds"
                :members="members"
                placeholder="Rechercher un participant…"
                aria-label="Rechercher un participant"
                @update:model-value="setParticipants"
              />

              <div class="flex flex-wrap items-center justify-between gap-2">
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
                  {{ formatEuros(effectiveTotal) }} / {{ formatEuros(itemPriceCents) }}
                </Badge>
              </div>

              <div v-if="effectiveShares.length === 0" class="text-sm text-muted-foreground">
                Sélectionnez des participants pour voir la répartition.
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
                  v-if="form.splitMode === 'custom' && customTotal !== itemPriceCents"
                  class="flex items-center gap-1.5 text-xs"
                  :class="customTotal < itemPriceCents ? 'text-amber-700 dark:text-amber-400' : 'text-destructive'"
                >
                  <AlertCircleIcon class="size-3.5" />
                  <span v-if="customTotal < itemPriceCents">
                    Reste à répartir : {{ formatEuros(itemPriceCents - customTotal) }}
                  </span>
                  <span v-else>Dépassement : {{ formatEuros(customTotal - itemPriceCents) }}</span>
                </div>
              </div>
            </section>
          </template>
        </template>

        <div
          v-if="formError"
          class="rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          {{ formError }}
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" @click="isOpen = false">Annuler</Button>
          <Button type="submit" :disabled="saving">
            {{ saving ? 'Enregistrement…' : editing ? 'Enregistrer' : 'Ajouter' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
