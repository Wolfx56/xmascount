<script setup lang="ts">
import { ScaleIcon } from '@lucide/vue'

import ComingSoon from '@/components/common/ComingSoon.vue'

const year = new Date().getFullYear()
</script>

<template>
  <ComingSoon
    :eyebrow="`Noël ${year}`"
    title="Récapitulatif"
    description="Qui a payé quoi, qui doit combien, et à qui rembourser — sans calcul mental."
    note="Le calcul se fait en centimes pour éviter les erreurs d'arrondi, puis une proposition de virements simplifie les remboursements."
    :icon="ScaleIcon"
    :features="[
      'Solde par membre : payé, part due, différence',
      'Liste des remboursements suggérés : « Alice doit 12,50 € à Bob »',
      'Détail de toutes les dépenses, cadeaux et frais annexes',
      'Vérification que la somme des soldes est toujours nulle',
      'Affichage en euros au format français',
    ]"
  />
</template>
