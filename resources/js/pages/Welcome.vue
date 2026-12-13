<script setup lang="ts">
import laravel from '../../images/laravel.svg'

const docs = 'https://laravel.com/go/docs'
</script>

<template>
    <main class="flex min-h-screen items-center bg-default py-12 text-default">
        <UContainer class="w-full max-w-lg">
            <UCard variant="subtle">
                <div class="flex flex-col items-start gap-6">
                    <div class="flex w-full flex-wrap items-center justify-between gap-4">
                        <img
                            :src="laravel"
                            alt="Laravel"
                            class="h-12 w-auto dark:invert"
                        />
                        <UColorModeSelect aria-label="Color mode" />
                    </div>
                    <div class="flex flex-col items-start gap-2">
                        <UBadge
                            color="neutral"
                            variant="subtle"
                            label="Inertia + Vue"
                        />
                        <h1 class="text-2xl font-semibold text-highlighted">Welcome to Laravel for Go</h1>
                        <p class="text-muted">Build your next application with Laravel for Go, Inertia, and Vue.</p>
                    </div>
                    <UButton
                        :to="docs"
                        external
                        target="_blank"
                        icon="i-lucide-book-open"
                        label="Documentation"
                    />
                </div>
            </UCard>
        </UContainer>
    </main>
</template>
