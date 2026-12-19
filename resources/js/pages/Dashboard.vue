<script setup lang="ts">
import AppLayout from '@/layouts/app/Index.vue'
</script>

<template>
    <AppLayout title="Dashboard">
        <UPage>
            <UPageHeader
                title="Dashboard"
                description="This is your authenticated application area."
            />

            <UPageBody>
                <UPageCard
                    title="Welcome to the Laravel for Go + Nuxt UI Starter Kit"
                    description="You are logged in!"
                    variant="subtle"
                />
            </UPageBody>
        </UPage>
    </AppLayout>
</template>
