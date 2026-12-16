<script setup lang="ts">
import { Toaster } from '@/components/ui/sonner'
import AppShell from '@/components/layout/AppShell.vue'
</script>

<template>
  <AppShell />
  <Toaster position="top-right" :offset="80" :mobile-offset="{ top: 76, right: 12 }" rich-colors close-button />
</template>
