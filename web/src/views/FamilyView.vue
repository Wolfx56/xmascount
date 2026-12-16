<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArchiveIcon,
  CheckIcon,
  LinkIcon,
  PencilIcon,
  PlusIcon,
  ShieldCheckIcon,
  UsersIcon,
} from '@lucide/vue'
import { toast } from 'vue-sonner'

import PageHeader from '@/components/common/PageHeader.vue'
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
import { initials, textColorFor } from '@/lib/format'
import { filterMembers, sortMembers } from '@/lib/members'
import type { Member, MembersResponse, Role } from '@/lib/types'
import { useSessionStore } from '@/stores/session'

const router = useRouter()
const session = useSessionStore()

const palette = ['#9E1B32', '#14532D', '#C9A227', '#7C3AED', '#0F766E', '#B45309', '#1D4ED8', '#9D174D']

const members = ref<Member[]>([])
const loading = ref(true)
const error = ref<string | null>(null)
const memberSearch = ref('')

const dialogOpen = ref(false)
const editing = ref<Member | null>(null)
const saving = ref(false)
const confirmOpen = ref(false)
const archiving = ref<Member | null>(null)

const form = reactive({
  name: '',
  email: '',
  color: palette[0],
  role: 'member' as Role,
})

const activeCount = computed(() => members.value.filter((member) => member.active).length)
const adminCount = computed(
  () => members.value.filter((member) => member.active && member.role === 'admin').length,
)
const linkedCount = computed(
  () => members.value.filter((member) => member.active && member.keycloakLinked).length,
)
const sortedMembers = computed(() => sortMembers(members.value))
const visibleMembers = computed(() => filterMembers(sortedMembers.value, memberSearch.value))

onMounted(loadMembers)

async function loadMembers() {
  loading.value = true
  try {
    const data = await api.get<MembersResponse>('/members')
    members.value = data.members
    error.value = null
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Impossible de charger les membres.'
    notifyError(err)
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.email = ''
  form.color = palette[members.value.length % palette.length]
  form.role = 'member'
  dialogOpen.value = true
}

function openEdit(member: Member) {
  editing.value = member
  form.name = member.name
  form.email = member.email
  form.color = member.color
  form.role = member.role
  dialogOpen.value = true
}

async function save() {
  const name = form.name.trim()
  if (!name) {
    toast.error('Le nom est obligatoire.')
    return
  }
  saving.value = true
  try {
    const payload = {
      name,
      email: form.email.trim(),
      color: form.color,
      role: form.role,
    }
    if (editing.value) {
      await api.patch<Member>(`/members/${editing.value.id}`, payload)
      toast.success('Membre mis à jour.')
    } else {
      await api.post<Member>('/members', payload)
      toast.success('Membre ajouté à la famille.')
    }
    dialogOpen.value = false
    await loadMembers()
    await refreshSession()
  } catch (err) {
    notifyError(err)
  } finally {
    saving.value = false
  }
}

function askArchive(member: Member) {
  archiving.value = member
  confirmOpen.value = true
}

async function archive() {
  const target = archiving.value
  if (!target) return
  try {
    await api.delete<Member>(`/members/${target.id}`)
    toast.success(`${target.name} a été archivé.`)
    confirmOpen.value = false
    await loadMembers()
    await refreshSession()
  } catch (err) {
    notifyError(err)
  }
}

async function reactivate(member: Member) {
  try {
    await api.patch<Member>(`/members/${member.id}`, { active: true })
    toast.success(`${member.name} est de nouveau actif.`)
    await loadMembers()
  } catch (err) {
    notifyError(err)
  }
}

async function refreshSession() {
  await session.load(true)
  if (!session.isAdmin) {
    await router.push('/cadeaux')
  }
}

function notifyError(err: unknown) {
  if (err instanceof ApiError && err.status === 401) {
    window.location.assign('/auth/login?redirect=%2Ffamille')
    return
  }
  toast.error(err instanceof Error ? err.message : 'Une erreur est survenue.')
}
</script>

<template>
  <PageHeader
    eyebrow="Administration"
    title="Famille"
    description="Les personnes qui participent aux cadeaux, aux frais et aux repas. Seuls les administrateurs peuvent modifier cette liste."
  >
    <template #actions>
      <Button @click="openCreate">
        <PlusIcon class="size-4" />
        Ajouter un membre
      </Button>
    </template>
  </PageHeader>

  <div class="mb-4 grid grid-cols-2 gap-2 sm:mb-5 sm:gap-3 sm:grid-cols-3">
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-primary/10 text-primary">
        <UsersIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Membres actifs</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ activeCount }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-gold/20 text-accent-foreground">
        <ShieldCheckIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Administrateurs</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ adminCount }}</p>
      </div>
    </div>
    <div class="christmas-card flex min-w-0 items-center gap-2.5 p-3 sm:gap-3 sm:p-4">
      <span class="grid size-8 shrink-0 place-items-center rounded-xl sm:size-10 bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
        <LinkIcon class="size-5" />
      </span>
      <div>
        <p class="text-[10px] uppercase leading-tight tracking-wide text-muted-foreground sm:text-xs">Comptes Keycloak liés</p>
        <p class="font-heading text-xl font-semibold sm:text-2xl">{{ linkedCount }}</p>
      </div>
    </div>
  </div>

  <div class="mb-4 flex gap-3 rounded-xl border border-gold/40 bg-accent/50 p-4 text-sm">
    <ShieldCheckIcon class="mt-0.5 size-5 shrink-0 text-gold" />
    <div>
      <p class="font-medium">Comment fonctionne l'accès ?</p>
      <p class="mt-0.5 text-muted-foreground">
        Toute personne autorisée dans le realm Keycloak peut se connecter. Un membre invité par email
        est rattaché automatiquement à sa première connexion. Le premier membre créé devient
        administrateur ; un rôle realm <code class="rounded bg-background/60 px-1">xmascount-admin</code>
        promeut également administrateur.
      </p>
    </div>
  </div>

  <div v-if="loading" class="christmas-card space-y-3 p-5">
    <Skeleton v-for="i in 4" :key="i" class="h-12 w-full" />
  </div>

  <div v-else-if="error" class="christmas-card flex flex-col items-center gap-3 p-10 text-center">
    <p class="text-sm text-muted-foreground">{{ error }}</p>
    <Button variant="outline" @click="loadMembers">Réessayer</Button>
  </div>

  <div v-else class="grid gap-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <Input
        v-model="memberSearch"
        type="search"
        placeholder="Rechercher un membre…"
        class="w-full sm:max-w-xs"
        aria-label="Rechercher un membre"
      />
      <p v-if="memberSearch" class="text-sm text-muted-foreground">
        {{ visibleMembers.length }} sur {{ members.length }}
      </p>
    </div>

    <div v-if="visibleMembers.length === 0" class="christmas-card px-4 py-10 text-center text-sm text-muted-foreground md:hidden">
      <template v-if="memberSearch">
        Aucun membre ne correspond à « {{ memberSearch }} ».
      </template>
      <template v-else>
        Aucun membre pour le moment. Ajoutez la première personne de la famille.
      </template>
    </div>
    <div v-else class="grid gap-2 md:hidden">
      <article
        v-for="member in visibleMembers"
        :key="member.id"
        class="christmas-card p-3"
        :class="!member.active ? 'opacity-60' : ''"
      >
        <div class="flex items-start gap-3">
          <Avatar class="size-10 shrink-0">
            <AvatarFallback
              :style="{ backgroundColor: member.color, color: textColorFor(member.color) }"
              class="font-semibold"
            >
              {{ initials(member.name) }}
            </AvatarFallback>
          </Avatar>
          <div class="min-w-0 flex-1">
            <p class="break-words font-medium">{{ member.name }}</p>
            <p class="break-all text-xs text-muted-foreground">{{ member.email || 'Sans email' }}</p>
            <div class="mt-2 flex flex-wrap gap-1.5">
              <Badge :variant="member.role === 'admin' ? 'default' : 'secondary'">
                <ShieldCheckIcon v-if="member.role === 'admin'" class="size-3" />
                {{ member.role === 'admin' ? 'Admin' : 'Membre' }}
              </Badge>
              <Badge variant="outline" class="gap-1">
                <LinkIcon class="size-3" />
                {{ member.keycloakLinked ? 'Lié' : 'Invité' }}
              </Badge>
              <Badge :variant="member.active ? 'secondary' : 'outline'">
                {{ member.active ? 'Actif' : 'Archivé' }}
              </Badge>
            </div>
          </div>
        </div>
        <div class="mt-3 flex gap-2">
          <Button variant="outline" size="sm" class="flex-1" @click="openEdit(member)">
            <PencilIcon class="size-4" />
            Modifier
          </Button>
          <Button
            v-if="member.active"
            variant="outline"
            size="sm"
            class="flex-1 text-destructive hover:text-destructive"
            @click="askArchive(member)"
          >
            <ArchiveIcon class="size-4" />
            Archiver
          </Button>
          <Button v-else variant="outline" size="sm" class="flex-1" @click="reactivate(member)">
            Réactiver
          </Button>
        </div>
      </article>
    </div>

    <div class="christmas-card hidden overflow-x-auto md:block">
      <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Membre</TableHead>
          <TableHead class="hidden md:table-cell">Email</TableHead>
          <TableHead>Rôle</TableHead>
          <TableHead class="hidden sm:table-cell">Keycloak</TableHead>
          <TableHead>Statut</TableHead>
          <TableHead class="text-right">Actions</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow
          v-for="member in visibleMembers"
          :key="member.id"
          :class="!member.active ? 'opacity-60' : ''"
        >
          <TableCell>
            <div class="flex items-center gap-3">
              <Avatar class="size-9">
                <AvatarFallback
                  :style="{ backgroundColor: member.color, color: textColorFor(member.color) }"
                  class="font-semibold"
                >
                  {{ initials(member.name) }}
                </AvatarFallback>
              </Avatar>
              <div>
                <p class="font-medium">{{ member.name }}</p>
                <p class="text-xs text-muted-foreground md:hidden">{{ member.email || 'Sans email' }}</p>
              </div>
            </div>
          </TableCell>
          <TableCell class="hidden text-muted-foreground md:table-cell">
            {{ member.email || '—' }}
          </TableCell>
          <TableCell>
            <Badge :variant="member.role === 'admin' ? 'default' : 'secondary'">
              <ShieldCheckIcon v-if="member.role === 'admin'" class="size-3" />
              {{ member.role === 'admin' ? 'Admin' : 'Membre' }}
            </Badge>
          </TableCell>
          <TableCell class="hidden sm:table-cell">
            <Badge variant="outline" class="gap-1">
              <LinkIcon class="size-3" />
              {{ member.keycloakLinked ? 'Lié' : 'Invité' }}
            </Badge>
          </TableCell>
          <TableCell>
            <Badge :variant="member.active ? 'secondary' : 'outline'">
              {{ member.active ? 'Actif' : 'Archivé' }}
            </Badge>
          </TableCell>
          <TableCell>
            <div class="flex justify-end gap-1">
              <Button
                variant="ghost"
                size="icon-sm"
                :aria-label="`Modifier ${member.name}`"
                @click="openEdit(member)"
              >
                <PencilIcon class="size-4" />
              </Button>
              <Button
                v-if="member.active"
                variant="ghost"
                size="icon-sm"
                class="text-destructive hover:text-destructive"
                :aria-label="`Archiver ${member.name}`"
                @click="askArchive(member)"
              >
                <ArchiveIcon class="size-4" />
              </Button>
              <Button
                v-else
                variant="outline"
                size="sm"
                @click="reactivate(member)"
              >
                Réactiver
              </Button>
            </div>
          </TableCell>
        </TableRow>

        <TableRow v-if="visibleMembers.length === 0">
          <TableCell colspan="6" class="py-10 text-center text-sm text-muted-foreground">
            <template v-if="memberSearch">
              Aucun membre ne correspond à « {{ memberSearch }} ».
            </template>
            <template v-else>
              Aucun membre pour le moment. Ajoutez la première personne de la famille.
            </template>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
    </div>
  </div>

  <Dialog v-model:open="dialogOpen">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ editing ? 'Modifier le membre' : 'Ajouter un membre' }}</DialogTitle>
        <DialogDescription>
          {{
            editing
              ? 'Les modifications sont visibles par toute la famille.'
              : 'La personne pourra se connecter dès que son compte Keycloak correspondra à cet email.'
          }}
        </DialogDescription>
      </DialogHeader>

      <form class="grid gap-4" @submit.prevent="save">
        <div class="grid gap-2">
          <Label for="member-name">Nom</Label>
          <Input
            id="member-name"
            v-model="form.name"
            required
            maxlength="80"
            placeholder="Mamie, Tonton Marc, Alice…"
          />
        </div>

        <div class="grid gap-2">
          <Label for="member-email">Email (optionnel)</Label>
          <Input
            id="member-email"
            v-model="form.email"
            type="email"
            placeholder="membre@exemple.fr"
          />
          <p class="text-xs text-muted-foreground">
            Sert à rattacher le compte Keycloak à la première connexion.
          </p>
        </div>

        <div class="grid gap-2">
          <Label>Rôle</Label>
          <Select v-model="form.role">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="Choisir un rôle" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="member">Membre</SelectItem>
              <SelectItem value="admin">Administrateur</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="grid gap-2">
          <Label>Couleur</Label>
          <div class="flex flex-wrap gap-2">
            <button
              v-for="color in palette"
              :key="color"
              type="button"
              class="grid size-8 place-items-center rounded-full ring-2 ring-offset-2 ring-offset-background transition"
              :class="form.color === color ? 'ring-gold' : 'ring-transparent'"
              :style="{ backgroundColor: color }"
              :aria-label="`Choisir la couleur ${color}`"
              @click="form.color = color"
            >
              <CheckIcon
                v-if="form.color === color"
                class="size-4"
                :style="{ color: textColorFor(color) }"
              />
            </button>
          </div>
        </div>

        <DialogFooter class="mt-2">
          <Button type="button" variant="outline" @click="dialogOpen = false">
            Annuler
          </Button>
          <Button type="submit" :disabled="saving">
            {{ saving ? 'Enregistrement…' : editing ? 'Enregistrer' : 'Ajouter' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>

  <AlertDialog v-model:open="confirmOpen">
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle>Archiver {{ archiving?.name }} ?</AlertDialogTitle>
        <AlertDialogDescription>
          Le membre ne pourra plus se connecter et disparaîtra des sélecteurs. Son historique de
          dépenses est conservé et reste visible dans le récapitulatif.
        </AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter>
        <AlertDialogCancel>Annuler</AlertDialogCancel>
        <AlertDialogAction
          class="bg-destructive text-white hover:bg-destructive/90"
          @click="archive"
        >
          Archiver
        </AlertDialogAction>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
