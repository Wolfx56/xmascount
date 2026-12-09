<script setup lang="ts">
import { ReceiptTextIcon } from '@lucide/vue'

import ComingSoon from '@/components/common/ComingSoon.vue'

const year = new Date().getFullYear()
</script>

<template>
  <ComingSoon
    :eyebrow="`Noël ${year}`"
    title="Frais annexes"
    description="Les achats qui ne sont pas des cadeaux : décoration, transport, boissons, emballage…"
    note="Même logique que les cadeaux : un montant, un payeur, des participants, et une catégorie pour s'y retrouver."
    :icon="ReceiptTextIcon"
    :features="[
      'Catégories : décoration, transport, boissons, emballage, autre',
      'Payeur et participants avec part égale ou personnalisée',
      'Date de l’achat et note facultative',
      'Filtres par catégorie et total cumulé',
      'Tout est inclus dans le récapitulatif général',
    ]"
  />
</template>
