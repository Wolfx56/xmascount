<script setup lang="ts">
import { computed, ref } from 'vue'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { initials, textColorFor } from '@/lib/format'
import { filterMembers, sortMembers } from '@/lib/members'
import type { Member } from '@/lib/types'

const props = withDefaults(
  defineProps<{
    modelValue: number[]
    members: Member[]
    currentMemberId?: number
    involvedMemberIds?: number[]
    placeholder?: string
    ariaLabel?: string
    hint?: string
  }>(),
  {
    currentMemberId: 0,
    involvedMemberIds: () => [],
    placeholder: 'Rechercher un membre…',
    ariaLabel: 'Rechercher un membre',
    hint: '',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: number[]]
}>()

const search = ref('')

/** Active members plus archived members that are already selected. */
const options = computed(() => {
  const list = props.members.filter(
    (member) => member.active || props.modelValue.includes(member.id),
  )
  return sortMembers(list)
})

const filteredMembers = computed(() => filterMembers(options.value, search.value))

function toggle(memberId: number) {
  if (props.modelValue.includes(memberId)) {
    emit(
      'update:modelValue',
      props.modelValue.filter((id) => id !== memberId),
    )
    return
  }
  emit('update:modelValue', [...props.modelValue, memberId])
}
</script>

<template>
  <div class="grid gap-2">
    <Input
      v-model="search"
      class="h-8"
      type="search"
      :placeholder="placeholder"
      :aria-label="ariaLabel"
    />
    <div
      class="grid max-h-40 gap-1.5 overflow-y-auto rounded-lg border border-border/70 bg-background/60 p-2 sm:grid-cols-2"
    >
      <label
        v-for="member in filteredMembers"
        :key="member.id"
        class="flex min-h-11 cursor-pointer items-center gap-2 rounded-lg px-2 py-2.5 transition-colors hover:bg-muted/60 sm:min-h-0 sm:py-1.5"
      >
        <Checkbox
          :model-value="modelValue.includes(member.id)"
          @update:model-value="toggle(member.id)"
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
        <Badge v-else-if="involvedMemberIds.includes(member.id)" variant="outline" class="text-[10px]">
          Payeur / participant
        </Badge>
        <Badge v-else-if="!member.active" variant="outline" class="text-[10px]">Archivé</Badge>
      </label>
    </div>
    <p v-if="filteredMembers.length === 0" class="text-xs text-muted-foreground">
      Aucun membre ne correspond à la recherche.
    </p>
    <p v-if="hint" class="text-xs text-muted-foreground">{{ hint }}</p>
  </div>
</template>
