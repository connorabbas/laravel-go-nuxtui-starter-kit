<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui'

import AppLayout from './Header.vue'

defineProps<{
    title: string
    subPageNavItems?: NavigationMenuItem[]
}>()
</script>

<template>
    <AppLayout
        :page-title="title"
        :sub-page-nav-items="subPageNavItems"
    >
        <template #actions>
            <slot name="actions" />
        </template>

        <slot />
    </AppLayout>
</template>
