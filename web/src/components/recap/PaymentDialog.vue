<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { AlertCircleIcon, CheckIcon, HandCoinsIcon } from '@lucide/vue'

import MemberCombobox from '@/components/common/MemberCombobox.vue'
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
import { ApiError, api } from '@/lib/api'
import { formatEuros, todayISO } from '@/lib/format'
import { formatCentsForInput, maxReimbursableCents, parseEuroToCents } from '@/lib/money'
import type { RecapBalance, Reimbursement } from '@/lib/types'

interface PaymentPreset {
  fromMemberId?: number
  toMemberId?: number
  amountCents?: number
}

const props = defineProps<{
  open: boolean
  balances: RecapBalance[]
  preset?: PaymentPreset | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: [reimbursement: Reimbursement]
  stale: []
}>()

const form = reactive({
  fromMemberId: null as number | null,
  toMemberId: null as number | null,
  amount: '',
  paidOn: todayISO(),
  note: '',
})
const saving = ref(false)
const formError = ref<string | null>(null)

const isOpen = computed({
  get: () => props.open,
  set: (value: boolean) => emit('update:open', value),
})

const debtors = computed(() =>
  props.balances.filter((balance) => balance.balanceCents < 0).map((balance) => balance.member),
)
const creditors = computed(() =>
  props.balances.filter((balance) => balance.balanceCents > 0).map((balance) => balance.member),
)
const fromBalance = computed(
  () => props.balances.find((balance) => balance.member.id === form.fromMemberId) ?? null,
)
const toBalance = computed(
  () => props.balances.find((balance) => balance.member.id === form.toMemberId) ?? null,
)
const maxAmountCents = computed(() =>
  maxReimbursableCents(fromBalance.value?.balanceCents ?? 0, toBalance.value?.balanceCents ?? 0),
)

watch(
  () => props.open,
  (open) => {
    if (open) reset()
  },
)

function reset() {
  form.fromMemberId = props.preset?.fromMemberId ?? null
  form.toMemberId = props.preset?.toMemberId ?? null
  form.amount = props.preset?.amountCents ? formatCentsForInput(props.preset.amountCents) : ''
  form.paidOn = todayISO()
  form.note = ''
  formError.value = null
}

async function submit() {
  if (saving.value) return
  formError.value = null

  if (!form.fromMemberId || !form.toMemberId) {
    formError.value = 'Sélectionnez un payeur et un bénéficiaire.'
    return
  }
  if (form.fromMemberId === form.toMemberId) {
    formError.value = 'Sélectionnez deux membres différents.'
    return
  }
  const amountCents = parseEuroToCents(form.amount)
  if (amountCents === null || amountCents <= 0) {
    formError.value = 'Saisissez un montant supérieur à zéro.'
    return
  }
  if (maxAmountCents.value <= 0) {
    formError.value = 'Ce paiement n’est pas possible avec les soldes actuels.'
    return
  }
  if (amountCents > maxAmountCents.value) {
    formError.value = `Le montant ne peut pas dépasser ${formatEuros(maxAmountCents.value)}.`
    return
  }
  if (!form.paidOn) {
    formError.value = 'Choisissez une date de paiement.'
    return
  }

  saving.value = true
  try {
    const created = await api.post<Reimbursement>('/reimbursements', {
      fromMemberId: form.fromMemberId,
      toMemberId: form.toMemberId,
      amountCents,
      paidOn: form.paidOn,
      note: form.note.trim(),
    })
    emit('saved', created)
    isOpen.value = false
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      formError.value = 'Les soldes ont changé. Vérifiez le payeur et le bénéficiaire, puis réessayez.'
      form.fromMemberId = null
      form.toMemberId = null
      emit('stale')
      return
    }
    if (err instanceof ApiError && err.status === 401) {
      window.location.assign('/auth/login?redirect=%2Frecap')
      return
    }
    formError.value = err instanceof Error ? err.message : 'Impossible d’enregistrer le paiement.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent class="max-h-[92vh] overflow-y-auto sm:max-w-md">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          <HandCoinsIcon class="size-5 text-primary" />
          Enregistrer un paiement
        </DialogTitle>
        <DialogDescription>
          Indiquez ce qui a réellement été versé. Les soldes et les remboursements restants sont
          recalculés automatiquement.
        </DialogDescription>
      </DialogHeader>

      <form class="grid gap-4" @submit.prevent="submit">
        <div class="grid gap-2">
          <Label>Payeur</Label>
          <MemberCombobox
            v-model="form.fromMemberId"
            :members="debtors"
            placeholder="Qui a payé ?"
            empty-label="Personne ne doit d’argent"
          />
          <p v-if="fromBalance" class="text-xs text-muted-foreground">
            Reste à payer : {{ formatEuros(-fromBalance.balanceCents) }}
          </p>
        </div>

        <div class="grid gap-2">
          <Label>Bénéficiaire</Label>
          <MemberCombobox
            v-model="form.toMemberId"
            :members="creditors"
            placeholder="Qui a reçu ?"
            empty-label="Personne n’a d’argent à recevoir"
          />
          <p v-if="toBalance" class="text-xs text-muted-foreground">
            Reste à recevoir : {{ formatEuros(toBalance.balanceCents) }}
          </p>
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <div class="grid gap-2">
            <Label for="payment-amount">Montant (€)</Label>
            <Input
              id="payment-amount"
              v-model="form.amount"
              inputmode="decimal"
              placeholder="0,00"
              autocomplete="off"
            />
          </div>
          <div class="grid gap-2">
            <Label for="payment-date">Date du paiement</Label>
            <Input id="payment-date" v-model="form.paidOn" type="date" />
          </div>
        </div>

        <p v-if="maxAmountCents > 0" class="text-xs text-muted-foreground">
          Maximum possible : {{ formatEuros(maxAmountCents) }}.
        </p>

        <div class="grid gap-2">
          <Label for="payment-note">Note (facultatif)</Label>
          <Input
            id="payment-note"
            v-model="form.note"
            maxlength="500"
            placeholder="Virement, espèces, Lydia…"
            autocomplete="off"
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
            {{ saving ? 'Enregistrement…' : 'Enregistrer' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
