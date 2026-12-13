<script setup lang="ts">
import AppShell from '@/layouts/AppShell.vue'
</script>

<template>
    <AppShell>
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
    </AppShell>
</template>
