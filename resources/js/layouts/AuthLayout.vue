<script setup lang="ts">
import { Link } from '@inertiajs/vue3'

import FlashAlerts from '@/components/FlashAlerts.vue'
import { route } from '@/utils/route'
</script>

<template>
    <main class="relative flex min-h-dvh items-center justify-center px-4 pt-24 pb-8">
        <Link
            :href="route('home')"
            aria-label="Back to home"
            class="absolute start-4 top-4 inline-flex size-11 items-center justify-center rounded-full bg-elevated text-default hover:bg-accented sm:start-8 sm:top-8"
        >
            <UIcon
                name="i-lucide-chevron-left"
                class="size-5"
            />
        </Link>

        <div class="flex w-full max-w-md flex-col gap-4">
            <FlashAlerts />
            <UPageCard variant="outline">
                <slot />
            </UPageCard>
        </div>
    </main>
</template>
