<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3'

import { route } from '@/utils/route'
import laravel from '../../images/laravel.svg'

const docs = 'https://laravel.com/go/docs'
const page = usePage()
</script>

<template>
    <main class="flex min-h-screen items-center bg-default py-12 text-default">
        <UContainer class="w-full max-w-lg">
            <UCard variant="outline">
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
                    <div class="flex flex-wrap items-center gap-3">
                        <Link
                            v-if="page.props.auth.user"
                            :href="route('dashboard')"
                            class="rounded-md bg-primary px-3 py-2 text-sm font-medium text-inverted hover:bg-primary/75"
                        >
                            Dashboard
                        </Link>
                        <template v-else>
                            <Link
                                :href="route('auth.register.create')"
                                class="rounded-md bg-primary px-3 py-2 text-sm font-medium text-inverted hover:bg-primary/75"
                            >
                                Create an account
                            </Link>
                            <Link
                                :href="route('auth.login.create')"
                                class="rounded-md bg-elevated px-3 py-2 text-sm font-medium text-default hover:bg-accented"
                            >
                                Log in
                            </Link>
                        </template>
                        <UButton
                            :to="docs"
                            external
                            target="_blank"
                            color="neutral"
                            variant="ghost"
                            icon="i-lucide-book-open"
                            label="Documentation"
                        />
                    </div>
                </div>
            </UCard>
        </UContainer>
    </main>
</template>
