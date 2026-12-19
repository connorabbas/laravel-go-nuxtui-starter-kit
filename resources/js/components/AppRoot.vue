<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3'
import { useToast } from '@nuxt/ui/composables'
import { onMounted, onUnmounted } from 'vue'

import type { Flash } from '@/types/generated'
import { flashPresentationByTone } from '@/utils/flash'

const page = usePage()
const toast = useToast()
const shown = new Set<string>()

function show(message?: Flash) {
    if (message?.presentation !== 'toast' || shown.has(message.id)) {
        return
    }

    shown.add(message.id)
    toast.add({
        ...flashPresentationByTone[message.tone],
        id: message.id,
        description: message.message,
    })
}

const unsubscribe: (() => void)[] = []

onMounted(() => {
    unsubscribe.push(
        router.on('flash', ({ detail }) => show(detail.flash.message)),
        router.on('httpException', (event) => {
            const { status, data } = event.detail.response
            if (status < 500 || status >= 600 || typeof data !== 'object' || typeof data?.errorToast !== 'string') {
                return
            }

            event.preventDefault()
            toast.add({
                ...flashPresentationByTone.error,
                description: data.errorToast,
            })
        }),
        router.on('networkError', (event) => {
            event.preventDefault()
            toast.add({
                color: 'error',
                title: 'Connection Error',
                description: 'An unexpected error occurred while loading this page. Please try again.',
                icon: 'i-lucide-wifi-off',
            })
        }),
    )
    show(page.flash?.message)
})

onUnmounted(() => unsubscribe.forEach((off) => off()))
</script>

<template>
    <UApp>
        <slot />
    </UApp>
</template>
