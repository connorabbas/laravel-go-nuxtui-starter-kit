<script setup lang="ts">
import { Form, Link, usePage } from '@inertiajs/vue3'

import FlashAlerts from '@/components/FlashAlerts.vue'
import { route } from '@/utils/route'
import laravel from '../../images/laravel.svg'

const page = usePage()
</script>

<template>
    <UHeader :toggle="false">
        <template #left>
            <Link
                :href="route('dashboard')"
                aria-label="Dashboard"
            >
                <img
                    :src="laravel"
                    alt=""
                    class="h-6 w-auto shrink-0 dark:invert"
                />
            </Link>
        </template>

        <template #right>
            <span class="hidden text-sm text-toned sm:inline">{{ page.props.auth.user?.name }}</span>
            <Form
                v-slot="{ processing }"
                :action="route('auth.logout')"
                method="post"
            >
                <UButton
                    type="submit"
                    color="neutral"
                    variant="ghost"
                    :loading="processing"
                    :disabled="processing"
                    label="Log out"
                />
            </Form>
        </template>
    </UHeader>

    <UMain>
        <UContainer>
            <FlashAlerts />
            <slot />
        </UContainer>
    </UMain>
</template>
