<script setup lang="ts">
import SettingsLayout from '@/layouts/Settings.vue'
</script>

<template>
    <SettingsLayout title="Appearance">
        <UCard
            title="Appearance settings"
            description="Update the appearance settings for this browser"
            class="max-w-xl"
            variant="subtle"
        >
            <div class="max-w-xs">
                <UColorModeSelect
                    aria-label="Color mode"
                    class="w-full"
                />
            </div>
        </UCard>
    </SettingsLayout>
</template>
