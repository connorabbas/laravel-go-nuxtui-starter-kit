<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import type { NavigationMenuItem } from '@nuxt/ui'
import { computed } from 'vue'

import AppLogo from '@/components/AppLogo.vue'
import FlashAlerts from '@/components/FlashAlerts.vue'
import { useAppLayout } from '@/composables/useAppLayout'
import { route } from '@/utils/route'

withDefaults(
    defineProps<{
        pageTitle?: string
        subPageNavItems?: NavigationMenuItem[]
    }>(),
    { pageTitle: 'Application' },
)

const { navMenuItems, userMenuItems, user } = useAppLayout()

const groups = computed(() => [
    {
        id: 'links',
        label: 'Go to',
        items: navMenuItems.value.flat().map(({ label, icon, to, target, external }) => ({
            label,
            icon,
            to,
            target,
            external,
        })),
    },
])
</script>

<template>
    <UDashboardGroup
        unit="rem"
        storage="local"
        :storage-options="{ initOnMounted: true }"
        class="bg-default"
    >
        <UDashboardSidebar
            id="default"
            collapsible
            resizable
            :collapsed-size="4"
            class="bg-elevated/25"
            :ui="{ footer: 'lg:border-t lg:border-default' }"
        >
            <template #header="{ collapsed }">
                <div class="flex w-full justify-center">
                    <Link
                        :href="route('dashboard')"
                        aria-label="Application logo"
                    >
                        <UIcon
                            v-if="collapsed"
                            name="i-simple-icons-laravel"
                            class="size-6 lg:size-8"
                        />
                        <AppLogo
                            v-else
                            class="h-6 w-auto shrink-0"
                        />
                    </Link>
                </div>
            </template>

            <template #default="{ collapsed }">
                <UDashboardSearchButton
                    :collapsed="collapsed"
                    class="bg-transparent ring-default"
                />

                <UNavigationMenu
                    :collapsed="collapsed"
                    :items="navMenuItems[0]"
                    orientation="vertical"
                    tooltip
                    popover
                />

                <UNavigationMenu
                    :collapsed="collapsed"
                    :items="navMenuItems[1]"
                    orientation="vertical"
                    tooltip
                    class="mt-auto"
                />
            </template>

            <template #footer="{ collapsed }">
                <UDropdownMenu
                    v-if="user"
                    :items="userMenuItems"
                    :content="{ align: 'center', collisionPadding: 12 }"
                    :ui="{ content: collapsed ? 'w-48' : 'w-(--reka-dropdown-menu-trigger-width)' }"
                >
                    <UTooltip
                        :disabled="!collapsed"
                        :content="{ side: 'right' }"
                        text="Account"
                    >
                        <UButton
                            class="data-[state=open]:bg-elevated"
                            color="neutral"
                            variant="ghost"
                            block
                            :label="collapsed ? undefined : user.name"
                            :aria-label="collapsed ? `Account menu for ${user.name}` : undefined"
                            :icon="collapsed ? 'i-lucide-user' : undefined"
                            :trailing-icon="collapsed ? undefined : 'i-lucide-chevrons-up-down'"
                            :square="collapsed"
                            :ui="{ label: 'truncate', trailingIcon: 'text-dimmed' }"
                        />
                    </UTooltip>
                </UDropdownMenu>
            </template>
        </UDashboardSidebar>

        <UDashboardSearch
            :groups="groups"
            :color-mode="false"
            description="Find a page in the application."
        />

        <UDashboardPanel :ui="{ body: 'py-0!' }">
            <template #header>
                <UDashboardNavbar :title="pageTitle">
                    <template #leading>
                        <UDashboardSidebarCollapse />
                    </template>
                    <template #right>
                        <slot name="actions" />
                    </template>
                </UDashboardNavbar>

                <UDashboardToolbar v-if="subPageNavItems">
                    <div class="flex w-full flex-col gap-3 md:flex-row md:items-center">
                        <UNavigationMenu
                            :items="subPageNavItems"
                            highlight
                            class="-mx-1 flex-1"
                        />
                    </div>
                </UDashboardToolbar>
            </template>

            <template #body>
                <FlashAlerts />

                <slot />
            </template>
        </UDashboardPanel>
    </UDashboardGroup>
</template>
