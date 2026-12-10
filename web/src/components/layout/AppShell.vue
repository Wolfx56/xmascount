<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import {
  GiftIcon,
  LightbulbIcon,
  LogOutIcon,
  MoonIcon,
  ReceiptTextIcon,
  ScaleIcon,
  SunIcon,
  TreePineIcon,
  UsersIcon,
  UtensilsCrossedIcon,
} from '@lucide/vue'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useTheme } from '@/composables/useTheme'
import { api } from '@/lib/api'
import { initials, textColorFor } from '@/lib/format'
import { useSessionStore } from '@/stores/session'

const session = useSessionStore()
const route = useRoute()
const { isDark, toggle } = useTheme()

const appVersion = ref('')

onMounted(async () => {
  try {
    appVersion.value = (await api.getVersion()).version
  } catch {
    // The version is decorative: a failed lookup must not disturb the UI.
  }
})

const navItems = computed(() => {
  const items = [
    { to: '/cadeaux', label: 'Cadeaux', icon: GiftIcon },
    { to: '/idees', label: 'Idées', icon: LightbulbIcon },
    { to: '/frais', label: 'Frais annexes', icon: ReceiptTextIcon },
    { to: '/recap', label: 'Récap', icon: ScaleIcon },
    { to: '/repas', label: 'Repas', icon: UtensilsCrossedIcon },
  ]
  if (session.isAdmin) {
    items.push({ to: '/famille', label: 'Famille', icon: UsersIcon })
  }
  return items
})

const member = computed(() => session.member)
const isActive = (to: string) => route.path === to || route.path.startsWith(`${to}/`)

async function signOut() {
  await session.signOut()
}
</script>

<template>
  <div class="flex min-h-screen flex-col">
    <header class="frosted-header sticky top-0 z-40 border-b border-border/70">
      <div class="mx-auto flex w-full max-w-6xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
        <RouterLink to="/cadeaux" class="group flex items-center gap-3">
          <span class="relative grid size-11 place-items-center rounded-2xl bg-primary text-primary-foreground shadow-sm ring-1 ring-gold/40 transition-transform group-hover:-rotate-3">
            <TreePineIcon class="size-6" />
            <span class="absolute -right-1 -top-1 size-2.5 rounded-full bg-gold ring-2 ring-background" />
          </span>
          <span class="leading-tight">
            <span class="block font-heading text-2xl font-semibold tracking-tight">Xmascount</span>
            <span class="hidden text-xs text-muted-foreground sm:block">Cadeaux &amp; repas de Noël</span>
          </span>
        </RouterLink>

        <nav class="hidden items-center gap-1 md:flex">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="inline-flex items-center gap-2 rounded-full px-3.5 py-2 text-sm font-medium transition-colors"
            :class="isActive(item.to)
              ? 'bg-primary text-primary-foreground shadow-sm'
              : 'text-muted-foreground hover:bg-muted hover:text-foreground'"
          >
            <component :is="item.icon" class="size-4" />
            {{ item.label }}
          </RouterLink>
        </nav>

        <div class="flex items-center gap-1.5">
          <Button variant="ghost" size="icon" :aria-label="isDark ? 'Passer en thème clair' : 'Passer en thème sombre'" @click="toggle">
            <SunIcon v-if="isDark" class="size-4" />
            <MoonIcon v-else class="size-4" />
          </Button>

          <DropdownMenu v-if="member">
            <DropdownMenuTrigger as-child>
              <Button variant="ghost" class="gap-2 rounded-full pl-1.5 pr-2.5">
                <Avatar class="size-8">
                  <AvatarFallback
                    :style="{ backgroundColor: member.color, color: textColorFor(member.color) }"
                    class="font-semibold"
                  >
                    {{ initials(member.name) }}
                  </AvatarFallback>
                </Avatar>
                <span class="hidden max-w-32 truncate sm:inline">{{ member.name }}</span>
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-60">
              <DropdownMenuLabel class="flex flex-col gap-0.5">
                <span class="text-sm font-medium">{{ member.name }}</span>
                <span class="text-xs font-normal text-muted-foreground">{{ member.email || 'Sans email' }}</span>
                <span class="mt-1 text-[11px] font-normal uppercase tracking-wider text-accent-foreground">
                  {{ member.role === 'admin' ? 'Administrateur' : 'Membre' }}
                </span>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem @select="toggle">
                <MoonIcon v-if="!isDark" class="size-4" />
                <SunIcon v-else class="size-4" />
                {{ isDark ? 'Thème clair' : 'Thème sombre' }}
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem class="text-destructive focus:text-destructive" @select="signOut">
                <LogOutIcon class="size-4" />
                Se déconnecter
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      <nav class="flex gap-1 overflow-x-auto px-3 pb-2.5 md:hidden">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="inline-flex shrink-0 items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-medium transition-colors"
          :class="isActive(item.to)
            ? 'bg-primary text-primary-foreground'
            : 'text-muted-foreground hover:bg-muted hover:text-foreground'"
        >
          <component :is="item.icon" class="size-3.5" />
          {{ item.label }}
        </RouterLink>
      </nav>
    </header>

    <div v-if="session.error" class="border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-center text-sm text-destructive">
      {{ session.error }}
    </div>

    <main class="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-6 lg:py-10">
      <RouterView />
    </main>

    <footer class="border-t border-border/60 py-5">
      <div class="mx-auto flex w-full max-w-6xl flex-col items-center justify-between gap-2 px-4 text-xs text-muted-foreground sm:flex-row sm:px-6">
        <span>Xmascount — le tricount des fêtes de fin d'année.</span>
        <span class="inline-flex flex-wrap items-center justify-center gap-1.5 text-center">
          <span class="size-1.5 rounded-full bg-gold" />
          Fait avec soin pour la famille
          <template v-if="appVersion">
            <span aria-hidden="true">·</span>
            <span class="tabular-nums" title="Version de l'application">{{ appVersion }}</span>
          </template>
        </span>
      </div>
    </footer>
  </div>
</template>
