<script setup lang="ts">
defineProps<{
  title: string
  description?: string
  eyebrow?: string
}>()
</script>

<template>
  <div class="mb-5 flex flex-col gap-3 sm:mb-6 sm:flex-row sm:items-end sm:justify-between sm:gap-4">
    <div class="min-w-0">
      <p v-if="eyebrow" class="mb-1 text-xs font-semibold uppercase tracking-[0.22em] text-gold-ink">
        {{ eyebrow }}
      </p>
      <h1 class="font-heading text-2xl font-semibold sm:text-4xl">
        {{ title }}
      </h1>
      <p v-if="description" class="mt-1.5 max-w-2xl text-sm text-muted-foreground">
        {{ description }}
      </p>
    </div>
    <div v-if="$slots.actions" class="flex w-full flex-col gap-2 [&>*]:w-full sm:w-auto sm:flex-row sm:flex-wrap sm:[&>*]:w-auto">
      <slot name="actions" />
    </div>
  </div>
</template>
