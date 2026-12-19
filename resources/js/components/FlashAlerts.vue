<script setup lang="ts">
import { usePage } from '@inertiajs/vue3'
import { computed, ref } from 'vue'

import { flashPresentationByTone } from '@/utils/flash'

const page = usePage()
const dismissedId = ref<string>()
const alert = computed(() => {
    const message = page.flash?.message
    if (message?.presentation === 'alert' && message.id !== dismissedId.value) {
        return message
    }
})
</script>

<template>
    <UAlert
        v-if="alert"
        :key="alert.id"
        v-bind="flashPresentationByTone[alert.tone]"
        :description="alert.message"
        variant="subtle"
        close
        @update:open="dismissedId = alert.id"
    />
</template>
