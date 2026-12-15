<script setup lang="ts">
import FlashAlerts from '@/components/FlashAlerts.vue'
import { route } from '@/utils/route'
</script>

<template>
    <main class="relative flex min-h-dvh items-center justify-center px-4 py-20">
        <UButton
            icon="i-lucide-chevron-left"
            :to="route('home')"
            aria-label="Back to home"
            size="xl"
            color="neutral"
            variant="subtle"
            class="absolute top-8 left-8 z-10 rounded-full"
        />

        <div class="flex w-full max-w-md flex-col gap-4">
            <FlashAlerts />

            <UPageCard variant="subtle">
                <slot />
            </UPageCard>
        </div>
    </main>
</template>
