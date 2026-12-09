<script setup lang="ts">
import type { Component } from 'vue'
import { CheckIcon, SnowflakeIcon, SparklesIcon } from '@lucide/vue'

import { Badge } from '@/components/ui/badge'
import PageHeader from './PageHeader.vue'

defineProps<{
  eyebrow: string
  title: string
  description: string
  note: string
  icon: Component
  features: string[]
}>()
</script>

<template>
  <PageHeader :eyebrow="eyebrow" :title="title" :description="description">
    <template #actions>
      <Badge variant="outline" class="border-gold/50 bg-accent/60 text-accent-foreground">
        Bientôt disponible
      </Badge>
    </template>
  </PageHeader>

  <div class="christmas-card overflow-hidden">
    <div class="grid md:grid-cols-[1.15fr_0.85fr]">
      <div class="flex flex-col justify-center p-7 sm:p-10">
        <div class="mb-5 grid size-14 place-items-center rounded-2xl bg-primary/10 text-primary ring-1 ring-gold/30">
          <component :is="icon" class="size-7" />
        </div>
        <h2 class="font-heading text-2xl font-semibold">Cet espace se prépare</h2>
        <p class="mt-2 max-w-xl text-sm text-muted-foreground">{{ note }}</p>
        <ul class="mt-6 space-y-3">
          <li v-for="feature in features" :key="feature" class="flex gap-3 text-sm">
            <span class="mt-0.5 grid size-5 shrink-0 place-items-center rounded-full bg-pine/10 text-pine dark:bg-secondary/20 dark:text-secondary">
              <CheckIcon class="size-3.5" />
            </span>
            <span>{{ feature }}</span>
          </li>
        </ul>
      </div>

      <div class="relative hidden min-h-80 flex-col justify-between overflow-hidden bg-gradient-to-br from-primary via-primary to-pine p-8 text-primary-foreground md:flex">
        <SnowflakeIcon class="absolute -right-8 -top-8 size-44 text-white/10" />
        <SnowflakeIcon class="absolute -bottom-10 -left-6 size-36 text-gold/20" />
        <div class="relative">
          <p class="text-xs font-semibold uppercase tracking-[0.28em] text-cream">Noël approche</p>
          <p class="mt-3 max-w-xs font-heading text-3xl font-semibold leading-tight">
            Une tablée, des cadeaux, et zéro compte d'apothicaire.
          </p>
        </div>
        <div class="relative flex items-center gap-2 text-xs text-primary-foreground/80">
          <SparklesIcon class="size-4 text-gold" />
          Les données restent chez vous, dans SQLite.
        </div>
      </div>
    </div>
  </div>
</template>
