<script setup lang="ts">
import { computed } from 'vue'
import { CheckIcon, ChevronDownIcon } from '@lucide/vue'
import {
  ComboboxAnchor,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxItemIndicator,
  ComboboxPortal,
  ComboboxRoot,
  ComboboxTrigger,
  ComboboxViewport,
} from 'reka-ui'

import { sortMembers, normalizeText } from '@/lib/members'
import type { Member } from '@/lib/types'

const props = withDefaults(
  defineProps<{
    modelValue: number | null
    members: Member[]
    placeholder?: string
    emptyLabel?: string
    allowEmpty?: boolean
    disabled?: boolean
    id?: string
  }>(),
  {
    placeholder: 'Rechercher un membre…',
    emptyLabel: 'Personne pour le moment',
    allowEmpty: false,
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const selected = computed({
  get: () => props.modelValue ?? (props.allowEmpty ? 0 : null),
  set: (value: unknown) => {
    const id = typeof value === 'number' ? value : Number(value)
    emit('update:modelValue', id > 0 ? id : null)
  },
})

const sortedMembers = computed(() => sortMembers(props.members))

function displayValue(value: unknown): string {
  const id = Number(value)
  if (id <= 0) return ''
  return props.members.find((member) => member.id === id)?.name ?? ''
}
</script>

<template>
  <ComboboxRoot
    v-model="selected"
    :disabled="disabled"
    open-on-click
    open-on-focus
    class="w-full"
  >
    <ComboboxAnchor class="relative">
      <ComboboxInput
        :id="id || undefined"
        :display-value="displayValue"
        :placeholder="placeholder"
        :disabled="disabled"
        class="dark:bg-input/30 border-input focus-visible:border-ring focus-visible:ring-ring/50 h-9 w-full min-w-0 rounded-md border bg-transparent py-1 pl-2.5 pr-8 text-base shadow-xs outline-none transition-[color,box-shadow] placeholder:text-muted-foreground focus-visible:ring-3 disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 md:text-sm"
      />
      <ComboboxTrigger
        class="absolute inset-y-0 right-0 grid w-8 place-items-center text-muted-foreground disabled:pointer-events-none"
        aria-label="Ouvrir la liste"
      >
        <ChevronDownIcon class="size-4" />
      </ComboboxTrigger>
    </ComboboxAnchor>

    <ComboboxPortal>
      <ComboboxContent
        position="popper"
        :side-offset="4"
        class="z-50 max-h-[min(18rem,60dvh)] min-w-56 max-w-[calc(100vw-1.5rem)] overflow-hidden rounded-md border border-border bg-popover text-popover-foreground shadow-md"
      >
        <ComboboxViewport class="max-h-72 overflow-y-auto p-1">
          <ComboboxEmpty class="px-2 py-2 text-sm text-muted-foreground">
            Aucun membre trouvé.
          </ComboboxEmpty>

          <ComboboxItem
            v-if="allowEmpty"
            :value="0"
            class="relative flex w-full cursor-default select-none items-center gap-2 rounded-sm min-h-11 py-2.5 pl-2 pr-8 text-sm sm:min-h-0 sm:py-1.5 outline-hidden data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground data-[disabled]:pointer-events-none data-[disabled]:opacity-50"
          >
            <span class="text-muted-foreground">{{ emptyLabel }}</span>
            <span class="pointer-events-none absolute right-2 flex size-4 items-center justify-center">
              <ComboboxItemIndicator>
                <CheckIcon class="size-4" />
              </ComboboxItemIndicator>
            </span>
          </ComboboxItem>

          <ComboboxItem
            v-for="member in sortedMembers"
            :key="member.id"
            :value="member.id"
            class="relative flex w-full cursor-default select-none items-center gap-2 rounded-sm min-h-11 py-2.5 pl-2 pr-8 text-sm sm:min-h-0 sm:py-1.5 outline-hidden data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground data-[disabled]:pointer-events-none data-[disabled]:opacity-50"
          >
            <span class="min-w-0 flex-1 truncate">
              {{ member.name }}<span v-if="!member.active" class="text-muted-foreground"> (archivé)</span>
            </span>
            <span class="sr-only" aria-hidden="true">{{ normalizeText(member.name) }} {{ normalizeText(member.email) }}</span>
            <span class="pointer-events-none absolute right-2 flex size-4 items-center justify-center">
              <ComboboxItemIndicator>
                <CheckIcon class="size-4" />
              </ComboboxItemIndicator>
            </span>
          </ComboboxItem>
        </ComboboxViewport>
      </ComboboxContent>
    </ComboboxPortal>
  </ComboboxRoot>
</template>
