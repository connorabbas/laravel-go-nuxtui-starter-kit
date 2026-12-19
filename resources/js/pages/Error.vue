<script setup lang="ts">
import { usePage } from '@inertiajs/vue3'

import type { ErrorPage } from '@/types/generated'
import { route } from '@/utils/route'

defineProps<ErrorPage>()

const page = usePage()
</script>

<template>
    <UError
        class="[--ui-header-height:0px]"
        :error="{ statusCode: error.status, statusMessage: error.message }"
        :clear="false"
    >
        <template #links>
            <UButton
                :to="route(page.props.auth.user ? 'dashboard' : 'home')"
                size="lg"
                variant="solid"
                :label="page.props.auth.user ? 'Back to dashboard' : 'Back to home'"
            />
        </template>
    </UError>
</template>
