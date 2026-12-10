<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { AlertCircleIcon, CheckIcon, EyeOffIcon, LightbulbIcon, UsersIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'

import { Button } from '@/components/ui/button'
import MemberMultiSelect from '@/components/common/MemberMultiSelect.vue'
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
import { Textarea } from '@/components/ui/textarea'
import { ApiError, api } from '@/lib/api'
import type { GiftIdea, GiftIdeaPayload, Member } from '@/lib/types'
import { useSessionStore } from '@/stores/session'

const props = defineProps<{
  open: boolean
  idea?: GiftIdea | null
  members: Member[]
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: [idea: GiftIdea]
}>()

const session = useSessionStore()

const isOpen = computed({
  get: () => props.open,
  set: (value: boolean) => emit('update:open', value),
})

const selectedRecipients = computed(() =>
  props.members.filter((member) => form.recipientMemberIds.includes(member.id)),
)
const hidesFromRecipient = computed(
  () => form.recipientMode === 'member' && selectedRecipients.value.length > 0,
)
const hidesFromSelf = computed(
  () =>
    hidesFromRecipient.value &&
    Boolean(session.member?.id) &&
    form.recipientMemberIds.includes(session.member?.id ?? 0),
)

const form = reactive({
  title: '',
  url: '',
  notes: '',
  recipientMode: 'none' as 'none' | 'member' | 'text',
  recipientMemberIds: [] as number[],
  recipientName: '',
})

const saving = ref(false)
const formError = ref<string | null>(null)

const validationMessage = computed<string | null>(() => {
  if (!form.title.trim()) return 'Le titre est obligatoire.'
  if (form.url.trim() && !/^https?:\/\/\S+$/i.test(form.url.trim())) {
    return "L'URL doit commencer par http:// ou https://."
  }
  if (form.recipientMode === 'member' && form.recipientMemberIds.length === 0) {
    return 'Choisissez au moins un destinataire ou laissez le champ vide.'
  }
  if (form.recipientMode === 'text' && !form.recipientName.trim()) {
    return 'Saisissez le nom du destinataire ou laissez le champ vide.'
  }
  return null
})

watch(
  () => [props.open, props.idea] as const,
  ([open]) => {
    if (open) resetForm()
  },
)

function resetForm() {
  form.title = props.idea?.title ?? ''
  form.url = props.idea?.url ?? ''
  form.notes = props.idea?.notes ?? ''
  const recipientIDs = props.idea?.recipientMemberIds?.length
    ? props.idea.recipientMemberIds
    : props.idea?.recipientMemberId
      ? [props.idea.recipientMemberId]
      : []
  form.recipientMemberIds = recipientIDs
  form.recipientName = props.idea?.recipientName ?? ''
  if (recipientIDs.length > 0) {
    form.recipientMode = 'member'
  } else if (props.idea?.recipientName) {
    form.recipientMode = 'text'
  } else {
    form.recipientMode = 'none'
  }
  formError.value = null
}

async function submit() {
  formError.value = null
  if (validationMessage.value) {
    formError.value = validationMessage.value
    return
  }

  const payload: GiftIdeaPayload = {
    title: form.title.trim(),
    url: form.url.trim(),
    notes: form.notes.trim(),
  }
  if (form.recipientMode === 'member' && form.recipientMemberIds.length > 0) {
    payload.recipientMemberIds = [...form.recipientMemberIds]
  } else if (form.recipientMode === 'text' && form.recipientName.trim()) {
    payload.recipientName = form.recipientName.trim()
  }

  saving.value = true
  try {
    const endpoint = props.idea ? `/gift-ideas/${props.idea.id}` : '/gift-ideas'
    const saved = props.idea
      ? await api.patch<GiftIdea>(endpoint, payload)
      : await api.post<GiftIdea>(endpoint, payload)
    toast.success(props.idea ? 'Idée mise à jour.' : 'Idée ajoutée.')
    emit('saved', saved)
    isOpen.value = false
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      window.location.assign(`/auth/login?redirect=${encodeURIComponent(location.pathname)}`)
      return
    }
    const message = err instanceof Error ? err.message : 'Impossible d’enregistrer l’idée.'
    formError.value = message
    toast.error(message)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent class="max-h-[92vh] overflow-y-auto sm:max-w-xl">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          <LightbulbIcon class="size-5 text-primary" />
          {{ idea ? 'Modifier l’idée' : 'Ajouter une idée cadeau' }}
        </DialogTitle>
        <DialogDescription>
          Une idée n’a pas encore de prix ni de payeur. Elle pourra être transformée en cadeau
          quand elle sera choisie.
        </DialogDescription>
      </DialogHeader>

      <form class="grid gap-5" @submit.prevent="submit">
        <div class="grid gap-2">
          <Label for="idea-title">Idée</Label>
          <Input
            id="idea-title"
            v-model="form.title"
            maxlength="120"
            placeholder="Écouteurs, rallonge de chantier, livre…"
          />
        </div>

        <div class="grid gap-2">
          <Label for="idea-url">Lien (optionnel)</Label>
          <Input id="idea-url" v-model="form.url" maxlength="500" placeholder="https://…" />
        </div>

        <div class="grid gap-2">
          <Label>Pour qui ? (optionnel)</Label>
          <div class="flex flex-wrap gap-2">
            <Button
              type="button"
              size="sm"
              :variant="form.recipientMode === 'none' ? 'default' : 'outline'"
              @click="form.recipientMode = 'none'"
            >
              Personne en particulier
            </Button>
            <Button
              type="button"
              size="sm"
              :variant="form.recipientMode === 'member' ? 'default' : 'outline'"
              @click="form.recipientMode = 'member'"
            >
              <UsersIcon class="size-3.5" />
              Des membres
            </Button>
            <Button
              type="button"
              size="sm"
              :variant="form.recipientMode === 'text' ? 'default' : 'outline'"
              @click="form.recipientMode = 'text'"
            >
              <LightbulbIcon class="size-3.5" />
              Texte libre
            </Button>
          </div>

          <MemberMultiSelect
            v-if="form.recipientMode === 'member'"
            v-model="form.recipientMemberIds"
            :members="members"
            placeholder="Rechercher un destinataire…"
            aria-label="Rechercher un destinataire"
            hint="Sélectionnez une ou plusieurs personnes. L’idée est masquée à tous les destinataires sélectionnés."
          />
          <Input
            v-else-if="form.recipientMode === 'text'"
            v-model="form.recipientName"
            maxlength="120"
            placeholder="Mamie, les voisins…"
          />
        </div>

        <div
          v-if="hidesFromRecipient"
          class="flex items-start gap-2 rounded-lg border border-gold/40 bg-accent/50 px-3 py-2 text-sm"
        >
          <EyeOffIcon class="mt-0.5 size-4 shrink-0 text-gold" />
          <span>
            Cette idée sera invisible pour
            {{ selectedRecipients.map((member) => member.name).join(', ') }}, pour préserver la
            surprise.
            <template v-if="hidesFromSelf">
              Comme vous faites partie des destinataires, elle disparaîtra aussi de votre liste
              après enregistrement.
            </template>
          </span>
        </div>

        <div class="grid gap-2">
          <Label for="idea-notes">Notes (optionnel)</Label>
          <Textarea
            id="idea-notes"
            v-model="form.notes"
            maxlength="2000"
            rows="3"
            placeholder="Taille, couleur, boutique, référence…"
          />
        </div>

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
            {{ saving ? 'Enregistrement…' : idea ? 'Enregistrer' : 'Ajouter' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
