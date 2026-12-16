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
    { to: '/cadeaux', label: 'Cadeaux', shortLabel: 'Cadeaux', icon: GiftIcon },
    { to: '/idees', label: 'Idées', shortLabel: 'Idées', icon: LightbulbIcon },
    { to: '/frais', label: 'Frais annexes', shortLabel: 'Frais', icon: ReceiptTextIcon },
    { to: '/recap', label: 'Récap', shortLabel: 'Récap', icon: ScaleIcon },
    { to: '/repas', label: 'Repas', shortLabel: 'Repas', icon: UtensilsCrossedIcon },
  ]
  if (session.isAdmin) {
    items.push({ to: '/famille', label: 'Famille', shortLabel: 'Famille', icon: UsersIcon })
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
    <header class="frosted-header sticky top-0 z-40 border-b border-border/70 pt-[env(safe-area-inset-top)]">
      <div class="mx-auto flex w-full max-w-6xl items-center justify-between gap-2 px-3 py-2.5 sm:gap-4 sm:px-6 sm:py-3">
        <RouterLink to="/cadeaux" class="group flex min-w-0 items-center gap-2.5 sm:gap-3">
          <span class="relative grid size-9 shrink-0 place-items-center rounded-xl bg-primary text-primary-foreground shadow-sm ring-1 ring-gold/40 transition-transform group-hover:-rotate-3 sm:size-11 sm:rounded-2xl">
            <TreePineIcon class="size-5 sm:size-6" />
            <span class="absolute -right-1 -top-1 size-2.5 rounded-full bg-gold ring-2 ring-background" />
          </span>
          <span class="min-w-0 leading-tight">
            <span class="block truncate font-heading text-xl font-semibold tracking-tight sm:text-2xl">Xmascount</span>
            <span class="hidden text-xs text-muted-foreground sm:block">Cadeaux &amp; repas de Noël</span>
          </span>
        </RouterLink>

        <nav class="hidden items-center gap-1 md:flex" aria-label="Navigation principale">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="inline-flex min-h-11 items-center gap-2 rounded-full px-3.5 py-2 text-sm font-medium transition-colors"
            :class="isActive(item.to)
              ? 'bg-primary text-primary-foreground shadow-sm'
              : 'text-muted-foreground hover:bg-muted hover:text-foreground'"
          >
            <component :is="item.icon" class="size-4" />
            {{ item.label }}
          </RouterLink>
        </nav>

        <div class="flex shrink-0 items-center gap-1 sm:gap-1.5">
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
    </header>

    <div v-if="session.error" class="border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-center text-sm text-destructive">
      {{ session.error }}
    </div>

    <main class="mx-auto w-full max-w-6xl flex-1 px-3 py-5 pb-24 sm:px-6 sm:py-8 md:pb-10 lg:py-10">
      <RouterView />
    </main>

    <footer class="border-t border-border/60 pt-5 pb-[calc(5.5rem+env(safe-area-inset-bottom))] md:pb-5">
      <div class="mx-auto flex w-full max-w-6xl flex-col items-center justify-between gap-2 px-4 text-center text-xs text-muted-foreground sm:flex-row sm:px-6 sm:text-left">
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

    <nav
      class="fixed inset-x-0 bottom-0 z-40 border-t border-border/70 bg-background/95 pb-[env(safe-area-inset-bottom)] shadow-[0_-4px_16px_rgb(0_0_0/0.06)] backdrop-blur md:hidden"
      aria-label="Navigation principale"
    >
      <div class="mx-auto flex max-w-lg items-stretch justify-around px-1 pt-1">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="flex min-h-12 min-w-0 flex-1 flex-col items-center justify-center gap-0.5 rounded-lg px-1 py-1 text-center text-[10px] font-medium leading-tight transition-colors"
          :class="isActive(item.to)
            ? 'bg-primary text-primary-foreground'
            : 'text-muted-foreground hover:bg-muted hover:text-foreground'"
          :aria-label="item.label"
          :aria-current="isActive(item.to) ? 'page' : undefined"
        >
          <component :is="item.icon" class="size-5 shrink-0" />
          <span class="max-w-full truncate">{{ item.shortLabel }}</span>
        </RouterLink>
      </div>
    </nav>
  </div>
</template>
