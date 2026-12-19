<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3'
import type { NavigationMenuItem } from '@nuxt/ui'
import { computed } from 'vue'

import AppLogo from '@/components/AppLogo.vue'
import FlashAlerts from '@/components/FlashAlerts.vue'
import { route } from '@/utils/route'

const page = usePage()
const signedIn = computed(() => page.props.auth.user !== null)
const navMenuItems: NavigationMenuItem[] = [
    {
        label: 'Laravel for Go Docs',
        icon: 'i-lucide-book-open',
        to: 'https://laravel.com/go/docs',
        target: '_blank',
        external: true,
    },
    {
        label: 'Nuxt UI Docs',
        icon: 'i-lucide-book-open',
        to: 'https://ui.nuxt.com/',
        target: '_blank',
        external: true,
    },
]
</script>

<template>
    <div>
        <UHeader :ui="{ right: 'flex sm:gap-3' }">
            <template #left>
                <Link
                    :href="route('home')"
                    aria-label="Application logo"
                >
                    <AppLogo class="h-6 w-auto shrink-0" />
                </Link>
            </template>

            <UNavigationMenu
                :items="navMenuItems"
                aria-label="Documentation"
                variant="link"
            />

            <template #right>
                <UButton
                    v-if="signedIn"
                    :to="route('dashboard')"
                    color="neutral"
                    variant="outline"
                    icon="i-lucide-layout-dashboard"
                    aria-label="Dashboard"
                >
                    <span class="hidden sm:inline">Dashboard</span>
                </UButton>
                <template v-else>
                    <UButton
                        icon="i-lucide-log-in"
                        color="neutral"
                        variant="ghost"
                        class="lg:hidden"
                        :to="route('login')"
                        aria-label="Sign in"
                    />
                    <UButton
                        label="Sign in"
                        color="neutral"
                        variant="outline"
                        class="hidden lg:inline-flex"
                        :to="route('login')"
                    />
                    <UButton
                        label="Sign up"
                        color="neutral"
                        variant="solid"
                        trailing-icon="i-lucide-arrow-right"
                        class="hidden lg:inline-flex"
                        :to="route('registered-user.create')"
                    />
                </template>

                <UColorModeButton />

                <UButton
                    to="https://github.com/connorabbas/laravel-go-nuxtui-starter-kit"
                    target="_blank"
                    external
                    icon="i-simple-icons-github"
                    aria-label="GitHub"
                    color="neutral"
                    variant="ghost"
                />
            </template>

            <template #body>
                <UNavigationMenu
                    :items="navMenuItems"
                    aria-label="Mobile documentation"
                    orientation="vertical"
                    class="-mx-2.5"
                />
            </template>
        </UHeader>

        <UMain>
            <UContainer class="pt-4">
                <FlashAlerts />
            </UContainer>

            <slot />
        </UMain>

        <USeparator icon="i-simple-icons-laravel" />

        <UFooter>
            <template #left>
                <p class="text-sm text-muted">Built with Nuxt UI</p>
            </template>

            <template #right>
                <UButton
                    to="https://github.com/connorabbas/laravel-go-nuxtui-starter-kit"
                    target="_blank"
                    external
                    icon="i-simple-icons-github"
                    aria-label="GitHub"
                    color="neutral"
                    variant="ghost"
                />
            </template>
        </UFooter>
    </div>
</template>
