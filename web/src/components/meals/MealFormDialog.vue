<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { CalendarDaysIcon, ListPlusIcon, UtensilsCrossedIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'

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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { ApiError, api } from '@/lib/api'
import type { Meal, MealDay, MealItem, Member } from '@/lib/types'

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
  memberId: '0',
  note: '',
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
  return 'Un plat ou une boisson, avec la personne qui s’en occupe.'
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
  form.memberId = props.item?.memberId ? String(props.item.memberId) : '0'
  form.note = props.item?.note ?? ''
  formError.value = null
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
      const title = form.title.trim()
      if (!title) throw new Error('Le nom du plat est obligatoire.')
      const memberId = form.memberId === '0' ? null : Number(form.memberId)
      const payload = { title, memberId, note: form.note.trim() }
      if (editing.value && props.item) {
        await api.patch(`/meal-items/${props.item.id}`, {
          ...payload,
          done: props.item.done,
        })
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
    <DialogContent class="sm:max-w-md">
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
          <div class="grid gap-2">
            <Label>Qui s’en occupe ?</Label>
            <Select v-model="form.memberId">
              <SelectTrigger class="w-full">
                <SelectValue placeholder="Choisir un membre" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="0">Personne pour le moment</SelectItem>
                <SelectItem v-for="member in memberOptions" :key="member.id" :value="String(member.id)">
                  {{ member.name }}<span v-if="!member.active"> (archivé)</span>
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="grid gap-2">
            <Label for="meal-item-note">Note (optionnel)</Label>
            <Textarea id="meal-item-note" v-model="form.note" maxlength="1000" rows="2" placeholder="Recette, quantité, allergie…" />
          </div>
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
