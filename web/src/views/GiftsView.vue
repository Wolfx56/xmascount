<script setup lang="ts">
import { GiftIcon } from '@lucide/vue'

import ComingSoon from '@/components/common/ComingSoon.vue'

const year = new Date().getFullYear()
</script>

<template>
  <ComingSoon
    :eyebrow="`Noël ${year}`"
    title="Cadeaux"
    description="La liste des cadeaux, les personnes qui ont participé et la répartition de chaque achat."
    note="Chaque cadeau aura son prix, son payeur, son destinataire et les membres qui participent au financement."
    :icon="GiftIcon"
    :features="[
      'Liste des cadeaux avec statut : idée, acheté, emballé',
      'Destinataire membre de la famille ou texte libre',
      'Participants et part de chacun, répartition égale ou personnalisée',
      'Lien vers la boutique et notes utiles',
      'Total des cadeaux et part moyenne par participant',
    ]"
  />
</template>
