<script setup lang="ts">
import { Toaster } from '@/components/ui/sonner'
import AppShell from '@/components/layout/AppShell.vue'
</script>

<template>
  <AppShell />
  <Toaster position="top-right" rich-colors close-button />
</template>
