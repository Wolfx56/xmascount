<script setup lang="ts">
import { UtensilsCrossedIcon } from '@lucide/vue'

import ComingSoon from '@/components/common/ComingSoon.vue'

const year = new Date().getFullYear()
</script>

<template>
  <ComingSoon
    :eyebrow="`Noël ${year}`"
    title="Repas"
    description="Qui prépare quoi, pour quel jour et quel repas. Les sections s'organisent comme un menu de fête."
    note="Trois niveaux : un jour (24, 25 décembre…), un repas (déjeuner, dîner), puis les plats avec le membre qui s'en occupe."
    :icon="UtensilsCrossedIcon"
    :features="[
      'Sections par jour : 24 décembre, 25 décembre…',
      'Repas par section : déjeuner, dîner, brunch',
      'Plats avec membre assigné, note et case « fait »',
      'Réordonnancement simple des jours, repas et plats',
      'Aucun montant ici : les achats vont dans les frais annexes',
    ]"
  />
</template>
