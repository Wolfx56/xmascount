<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  CalendarDaysIcon,
  CheckCircle2Icon,
  ChevronDownIcon,
  ChevronUpIcon,
  ListChecksIcon,
  MoreVerticalIcon,
  PencilIcon,
  PlusIcon,
  Trash2Icon,
  UtensilsCrossedIcon,
  WalletIcon,
} from '@lucide/vue'
import { toast } from 'vue-sonner'

import PageHeader from '@/components/common/PageHeader.vue'
import MealFormDialog from '@/components/meals/MealFormDialog.vue'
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
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { useMembers } from '@/composables/useMembers'
import { ApiError, api } from '@/lib/api'
import { formatDate, formatEuros, initials, textColorFor } from '@/lib/format'
import type { Meal, MealDay, MealDaysResponse, MealItem } from '@/lib/types'

const year = new Date().getFullYear()
const days = ref<MealDay[]>([])
const loading = ref(true)
const error = ref<string | null>(null)
const moving = ref<string | null>(null)

const {
  members,
  loading: membersLoading,
  error: membersError,
  load: loadMembers,
  memberById,
} = useMembers()

const dialogOpen = ref(false)
const dialogMode = ref<'day' | 'meal' | 'item'>('day')
const parentDayId = ref<number | null>(null)
const parentMealId = ref<number | null>(null)
const editingDay = ref<MealDay | null>(null)
const editingMeal = ref<Meal | null>(null)
const editingItem = ref<MealItem | null>(null)

const confirmOpen = ref(false)
const deleting = ref(false)
const pendingDelete = ref<{ type: 'day' | 'meal' | 'item'; id: number; label: string } | null>(null)

const overallLoading = computed(() => loading.value || membersLoading.value)
const overallError = computed(() => error.value || membersError.value)
const mealCount = computed(() => days.value.reduce((total, day) => total + day.meals.length, 0))
const itemCount = computed(() =>
  days.value.reduce(
    (total, day) => total + day.meals.reduce((sum, meal) => sum + meal.items.length, 0),
    0,
  ),
)
const doneCount = computed(() =>
  days.value.reduce(
    (total, day) =>
      total + day.meals.reduce((sum, meal) => sum + meal.items.filter((item) => item.done).length, 0),
    0,
  ),
)
const mealTotalCents = computed(() =>
  days.value.reduce(
    (total, day) =>
      total +
      day.meals.reduce(
        (sum, meal) => sum + meal.items.reduce((acc, item) => acc + (item.amountCents > 0 ? item.amountCents : 0), 0),
        0,
      ),
    0,
  ),
)

onMounted(loadAll)

async function loadAll() {
  const results = await Promise.allSettled([loadMembers(true), loadDays()])
  for (const result of results) {
    if (result.status === 'rejected') notifyError(result.reason)
  }
}

async function loadDays() {
  loading.value = true
  try {
    const data = await api.get<MealDaysResponse>('/meal-days')
    days.value = data.days
    error.value = null
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Impossible de charger les repas.'
    throw err
  } finally {
    loading.value = false
  }
}

function resetDialog() {
  editingDay.value = null
  editingMeal.value = null
  editingItem.value = null
  parentDayId.value = null
  parentMealId.value = null
}

function openCreateDay() {
  resetDialog()
  dialogMode.value = 'day'
  dialogOpen.value = true
}

function openEditDay(day: MealDay) {
  resetDialog()
  dialogMode.value = 'day'
  editingDay.value = day
  dialogOpen.value = true
}

function openCreateMeal(day: MealDay) {
  resetDialog()
  dialogMode.value = 'meal'
  parentDayId.value = day.id
  dialogOpen.value = true
}

function openEditMeal(meal: Meal) {
  resetDialog()
  dialogMode.value = 'meal'
  editingMeal.value = meal
  parentDayId.value = meal.dayId
  dialogOpen.value = true
}

function openCreateItem(meal: Meal) {
  resetDialog()
  dialogMode.value = 'item'
  parentMealId.value = meal.id
  dialogOpen.value = true
}

function openEditItem(item: MealItem) {
  resetDialog()
  dialogMode.value = 'item'
  editingItem.value = item
  parentMealId.value = item.mealId
  dialogOpen.value = true
}

async function onSaved() {
  try {
    await loadDays()
  } catch (err) {
    notifyError(err)
  }
}

function askDelete(type: 'day' | 'meal' | 'item', id: number, label: string) {
  pendingDelete.value = { type, id, label }
  confirmOpen.value = true
}

async function confirmDelete() {
  const target = pendingDelete.value
  if (!target) return
  deleting.value = true
  try {
    const endpoint =
      target.type === 'day' ? '/meal-days' : target.type === 'meal' ? '/meals' : '/meal-items'
    await api.delete(`${endpoint}/${target.id}`)
    toast.success('Supprimé.')
    confirmOpen.value = false
    pendingDelete.value = null
    await loadDays()
  } catch (err) {
    notifyError(err)
  } finally {
    deleting.value = false
  }
}

async function move(type: 'day' | 'meal' | 'item', id: number, direction: 'up' | 'down') {
  const key = `${type}:${id}:${direction}`
  moving.value = key
  try {
    const endpoint =
      type === 'day' ? '/meal-days' : type === 'meal' ? '/meals' : '/meal-items'
    await api.patch(`${endpoint}/${id}/move`, { direction })
    await loadDays()
  } catch (err) {
    notifyError(err)
  } finally {
    moving.value = null
  }
}

async function toggleDone(item: MealItem) {
  const previous = item.done
  item.done = !item.done
  try {
    const payload: Record<string, unknown> = {
      title: item.title,
      memberId: item.memberId ?? null,
      note: item.note ?? '',
      done: item.done,
      amountCents: item.amountCents ?? 0,
    }
    if (item.amountCents > 0) {
      payload.split = { mode: 'custom', shares: item.shares ?? [] }
    }
    await api.patch(`/meal-items/${item.id}`, payload)
  } catch (err) {
    item.done = previous
    notifyError(err)
  }
}

function memberName(id: number | null | undefined): string {
  if (!id) return 'Non assigné'
  return memberById.value.get(id)?.name ?? 'Membre inconnu'
}

function memberColor(id: number | null | undefined): string {
  if (!id) return '#9E1B32'
  return memberById.value.get(id)?.color ?? '#9E1B32'
}

function notifyError(err: unknown) {
  if (err instanceof ApiError && err.status === 401) {
    window.location.assign('/auth/login?redirect=%2Frepas')
    return
  }
  toast.error(err instanceof Error ? err.message : 'Une erreur est survenue.')
}
</script>

<template>
  <PageHeader
    :eyebrow="`Noël ${year}`"
    title="Repas"
    description="Le menu des fêtes : les jours, les repas, les plats et la personne qui s'en occupe."
  >
    <template #actions>
      <Button @click="openCreateDay">
        <PlusIcon class="size-4" />
        Ajouter un jour
      </Button>
    </template>
  </PageHeader>

  <div class="mb-4 grid grid-cols-2 gap-2 sm:mb-5 sm:gap-3 lg:grid-cols-5">
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
        <CalendarDaysIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Jours</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ days.length }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-gold/20 text-accent-foreground">
        <UtensilsCrossedIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Repas</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ mealCount }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
        <ListChecksIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Plats</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ itemCount }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-muted text-muted-foreground">
        <CheckCircle2Icon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Prêts</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ doneCount }} / {{ itemCount }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
        <WalletIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Total repas</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl tabular-nums">{{ formatEuros(mealTotalCents) }}</p>
      </div>
    </div>
  </div>

  <div v-if="overallLoading" class="space-y-3">
    <Skeleton v-for="i in 3" :key="i" class="h-40 w-full rounded-2xl" />
  </div>

  <div v-else-if="overallError" class="christmas-card flex flex-col items-center gap-3 p-10 text-center">
    <p class="text-sm text-muted-foreground">{{ overallError }}</p>
    <Button variant="outline" @click="loadAll">Réessayer</Button>
  </div>

  <div v-else-if="days.length === 0" class="christmas-card flex flex-col items-center gap-4 px-6 py-14 text-center">
    <div class="grid size-16 place-items-center rounded-full bg-primary/10 text-primary ring-1 ring-gold/30">
      <UtensilsCrossedIcon class="size-7" />
    </div>
    <div>
      <h2 class="font-heading text-xl font-semibold sm:text-2xl">Le menu est encore vide</h2>
      <p class="mt-1 max-w-md text-sm text-muted-foreground">
        Ajoutez un jour de fête, puis ses repas et les plats que chacun prépare.
      </p>
    </div>
    <Button @click="openCreateDay">
      <PlusIcon class="size-4" />
      Ajouter le premier jour
    </Button>
  </div>

  <div v-else class="space-y-4">
    <section v-for="day in days" :key="day.id" class="christmas-card p-3 sm:p-5">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="flex items-start gap-3">
          <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
            <CalendarDaysIcon class="size-5" />
          </span>
          <div>
            <h2 class="font-heading text-xl font-semibold">{{ day.label }}</h2>
            <p class="text-xs text-muted-foreground">{{ day.date ? formatDate(day.date) : 'Date libre' }}</p>
          </div>
        </div>
        <div class="flex items-center gap-1">
          <Button size="sm" @click="openCreateMeal(day)">
            <PlusIcon class="size-4" />
            Repas
          </Button>
          <div class="hidden items-center gap-1 md:flex">
            <Button
              variant="ghost"
              size="icon-sm"
              :disabled="moving !== null"
              aria-label="Monter le jour"
              @click="move('day', day.id, 'up')"
            >
              <ChevronUpIcon class="size-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              :disabled="moving !== null"
              aria-label="Descendre le jour"
              @click="move('day', day.id, 'down')"
            >
              <ChevronDownIcon class="size-4" />
            </Button>
            <Button variant="ghost" size="icon-sm" aria-label="Modifier le jour" @click="openEditDay(day)">
              <PencilIcon class="size-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              class="text-destructive hover:text-destructive"
              aria-label="Supprimer le jour"
              @click="askDelete('day', day.id, day.label)"
            >
              <Trash2Icon class="size-4" />
            </Button>
          </div>
          <div class="md:hidden">
            <DropdownMenu>
              <DropdownMenuTrigger as-child>
                <Button variant="ghost" size="icon-sm" aria-label="Actions du jour">
                  <MoreVerticalIcon class="size-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem :disabled="moving !== null" @select="move('day', day.id, 'up')">
                  <ChevronUpIcon class="size-4" />
                  Monter le jour
                </DropdownMenuItem>
                <DropdownMenuItem :disabled="moving !== null" @select="move('day', day.id, 'down')">
                  <ChevronDownIcon class="size-4" />
                  Descendre le jour
                </DropdownMenuItem>
                <DropdownMenuItem @select="openEditDay(day)">
                  <PencilIcon class="size-4" />
                  Modifier le jour
                </DropdownMenuItem>
                <DropdownMenuItem
                  variant="destructive"
                  @select="askDelete('day', day.id, day.label)"
                >
                  <Trash2Icon class="size-4" />
                  Supprimer le jour
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
      </header>

      <div v-if="day.meals.length === 0" class="mt-4 rounded-xl border border-dashed border-border/80 px-4 py-6 text-center text-sm text-muted-foreground">
        Aucun repas pour ce jour.
        <button type="button" class="ml-1 font-medium text-primary underline underline-offset-2" @click="openCreateMeal(day)">
          Ajouter un repas
        </button>
      </div>

      <div v-else class="mt-4 grid gap-3 xl:grid-cols-2">
        <article v-for="meal in day.meals" :key="meal.id" class="rounded-xl border border-border/70 bg-background/50 p-3">
          <header class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <p class="font-medium">
                {{ meal.label }}
                <span v-if="meal.time" class="ml-1 text-xs font-normal text-muted-foreground">{{ meal.time }}</span>
              </p>
              <p class="text-xs text-muted-foreground">{{ meal.items.length }} plat{{ meal.items.length > 1 ? 's' : '' }}</p>
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <Button variant="ghost" size="icon-sm" aria-label="Ajouter un plat" @click="openCreateItem(meal)">
                <PlusIcon class="size-4" />
              </Button>
              <div class="hidden items-center gap-1 md:flex">
                <Button
                  variant="ghost"
                  size="icon-sm"
                  :disabled="moving !== null"
                  aria-label="Monter le repas"
                  @click="move('meal', meal.id, 'up')"
                >
                  <ChevronUpIcon class="size-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  :disabled="moving !== null"
                  aria-label="Descendre le repas"
                  @click="move('meal', meal.id, 'down')"
                >
                  <ChevronDownIcon class="size-4" />
                </Button>
                <Button variant="ghost" size="icon-sm" aria-label="Modifier le repas" @click="openEditMeal(meal)">
                  <PencilIcon class="size-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  class="text-destructive hover:text-destructive"
                  aria-label="Supprimer le repas"
                  @click="askDelete('meal', meal.id, meal.label)"
                >
                  <Trash2Icon class="size-4" />
                </Button>
              </div>
              <div class="md:hidden">
                <DropdownMenu>
                  <DropdownMenuTrigger as-child>
                    <Button variant="ghost" size="icon-sm" aria-label="Actions du repas">
                      <MoreVerticalIcon class="size-4" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem :disabled="moving !== null" @select="move('meal', meal.id, 'up')">
                      <ChevronUpIcon class="size-4" />
                      Monter le repas
                    </DropdownMenuItem>
                    <DropdownMenuItem :disabled="moving !== null" @select="move('meal', meal.id, 'down')">
                      <ChevronDownIcon class="size-4" />
                      Descendre le repas
                    </DropdownMenuItem>
                    <DropdownMenuItem @select="openEditMeal(meal)">
                      <PencilIcon class="size-4" />
                      Modifier le repas
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      variant="destructive"
                      @select="askDelete('meal', meal.id, meal.label)"
                    >
                      <Trash2Icon class="size-4" />
                      Supprimer le repas
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </div>
          </header>

          <div v-if="meal.items.length === 0" class="mt-2 rounded-lg border border-dashed border-border/70 px-3 py-4 text-center text-xs text-muted-foreground">
            Aucun plat.
            <button type="button" class="ml-1 font-medium text-primary underline underline-offset-2" @click="openCreateItem(meal)">
              Ajouter
            </button>
          </div>

          <ul v-else class="mt-2 divide-y divide-border/60">
            <li v-for="item in meal.items" :key="item.id" class="flex items-start gap-2 py-2">
              <Checkbox
                :model-value="item.done"
                class="mt-0.5"
                :aria-label="`${item.title} prêt`"
                @update:model-value="toggleDone(item)"
              />
              <div class="min-w-0 flex-1">
                <p class="text-sm" :class="item.done ? 'text-muted-foreground line-through' : ''">{{ item.title }}</p>
                <div class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted-foreground">
                  <span v-if="item.memberId" class="inline-flex items-center gap-1">
                    <Avatar class="size-4">
                      <AvatarFallback
                        :style="{ backgroundColor: memberColor(item.memberId), color: textColorFor(memberColor(item.memberId)) }"
                        class="text-[8px] font-semibold"
                      >
                        {{ initials(memberName(item.memberId)) }}
                      </AvatarFallback>
                    </Avatar>
                    {{ memberName(item.memberId) }}
                  </span>
                  <span v-else>Non assigné</span>
                  <Badge v-if="item.amountCents > 0" variant="secondary" class="tabular-nums">
                    {{ formatEuros(item.amountCents) }}
                  </Badge>
                  <span v-if="item.note" class="min-w-0 break-words">· {{ item.note }}</span>
                </div>
              </div>
              <div class="hidden shrink-0 items-center gap-1 md:flex">
                <Button
                  variant="ghost"
                  size="icon-sm"
                  :disabled="moving !== null"
                  aria-label="Monter le plat"
                  @click="move('item', item.id, 'up')"
                >
                  <ChevronUpIcon class="size-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  :disabled="moving !== null"
                  aria-label="Descendre le plat"
                  @click="move('item', item.id, 'down')"
                >
                  <ChevronDownIcon class="size-4" />
                </Button>
                <Button variant="ghost" size="icon-sm" aria-label="Modifier le plat" @click="openEditItem(item)">
                  <PencilIcon class="size-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  class="text-destructive hover:text-destructive"
                  aria-label="Supprimer le plat"
                  @click="askDelete('item', item.id, item.title)"
                >
                  <Trash2Icon class="size-4" />
                </Button>
              </div>
              <div class="shrink-0 md:hidden">
                <DropdownMenu>
                  <DropdownMenuTrigger as-child>
                    <Button variant="ghost" size="icon-sm" :aria-label="`Actions pour ${item.title}`">
                      <MoreVerticalIcon class="size-4" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem :disabled="moving !== null" @select="move('item', item.id, 'up')">
                      <ChevronUpIcon class="size-4" />
                      Monter le plat
                    </DropdownMenuItem>
                    <DropdownMenuItem :disabled="moving !== null" @select="move('item', item.id, 'down')">
                      <ChevronDownIcon class="size-4" />
                      Descendre le plat
                    </DropdownMenuItem>
                    <DropdownMenuItem @select="openEditItem(item)">
                      <PencilIcon class="size-4" />
                      Modifier le plat
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      variant="destructive"
                      @select="askDelete('item', item.id, item.title)"
                    >
                      <Trash2Icon class="size-4" />
                      Supprimer le plat
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </li>
          </ul>
        </article>
      </div>
    </section>
  </div>

  <MealFormDialog
    v-model:open="dialogOpen"
    :mode="dialogMode"
    :members="members"
    :parent-day-id="parentDayId"
    :parent-meal-id="parentMealId"
    :day="editingDay"
    :meal="editingMeal"
    :item="editingItem"
    @saved="onSaved"
  />

  <AlertDialog v-model:open="confirmOpen">
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle>Supprimer « {{ pendingDelete?.label }} » ?</AlertDialogTitle>
        <AlertDialogDescription>
          <template v-if="pendingDelete?.type === 'day'">
            Le jour, tous ses repas et tous ses plats seront supprimés.
          </template>
          <template v-else-if="pendingDelete?.type === 'meal'">
            Le repas et tous ses plats seront supprimés.
          </template>
          <template v-else>Le plat sera retiré du menu.</template>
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
