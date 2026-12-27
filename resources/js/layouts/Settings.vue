<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui'
import { computed } from 'vue'

import { useAppLayout } from '@/composables/useAppLayout'
import AppLayout from '@/layouts/app/Index.vue'
import { route } from '@/utils/route'

withDefaults(
    defineProps<{
        title: string
        description?: string
    }>(),
    { description: 'Manage your profile and account settings' },
)

const { currentRoute } = useAppLayout()
const items = computed<NavigationMenuItem[]>(() => [
    {
        label: 'Profile',
        icon: 'i-lucide-user-round',
        to: route('profile.edit'),
        active: currentRoute.value === 'profile.edit',
    },
    {
        label: 'Password',
        icon: 'i-lucide-key-round',
        to: route('settings.password.edit'),
        active: currentRoute.value === 'settings.password.edit',
    },
    {
        label: 'Two-Factor Auth',
        icon: 'i-lucide-shield-check',
        to: route('two-factor.show'),
        active: currentRoute.value === 'two-factor.show',
    },
    {
        label: 'Appearance',
        icon: 'i-lucide-palette',
        to: route('appearance.edit'),
        active: currentRoute.value === 'appearance.edit',
    },
])
</script>

<template>
    <AppLayout :title="`Settings - ${title}`">
        <UPageHeader
            :title="`Settings - ${title}`"
            :description="description"
        />

        <UPage>
            <template #left>
                <UPageAside>
                    <UNavigationMenu
                        :items="items"
                        aria-label="Settings navigation"
                        orientation="vertical"
                        variant="pill"
                    />
                </UPageAside>
            </template>

            <div class="lg:hidden">
                <UNavigationMenu
                    :items="items"
                    aria-label="Settings navigation"
                    orientation="vertical"
                    variant="pill"
                    class="mt-6 w-full"
                />
            </div>

            <UPageBody>
                <slot />
            </UPageBody>
        </UPage>
    </AppLayout>
</template>
