<script setup lang="ts">
import { Form } from '@inertiajs/vue3'
import { nextTick, ref } from 'vue'

import SettingsLayout from '@/layouts/Settings.vue'
import type { ProfilePage } from '@/types/generated'
import { route } from '@/utils/route'

const props = defineProps<ProfilePage>()
const name = ref(props.name)
const email = ref(props.email)

async function refreshSavedValues() {
    await nextTick()
    name.value = props.name
    email.value = props.email
}
</script>

<template>
    <SettingsLayout title="Profile">
        <UCard
            :as="{ title: 'h2' }"
            title="Profile"
            description="Update your name and email address"
            class="max-w-xl"
            variant="subtle"
        >
            <Form
                v-slot="{ errors, processing }"
                :action="route('profile.update')"
                method="patch"
                disable-while-processing
                novalidate
                class="space-y-4"
                @success="refreshSavedValues"
            >
                <UFormField
                    name="name"
                    label="Name"
                    required
                    :error="errors.name"
                >
                    <UInput
                        v-model="name"
                        name="name"
                        autocomplete="name"
                        class="w-full"
                    />
                </UFormField>

                <UFormField
                    name="email"
                    label="Email address"
                    required
                    :error="errors.email"
                >
                    <UInput
                        v-model="email"
                        name="email"
                        type="email"
                        autocomplete="email"
                        class="w-full"
                    />
                </UFormField>

                <div class="flex flex-wrap items-center gap-3">
                    <UButton
                        type="submit"
                        label="Save"
                        :loading="processing"
                        :disabled="processing"
                    />
                </div>
            </Form>

            <Form
                v-if="!emailVerified"
                v-slot="{ processing }"
                :action="route('verification.send', undefined, { source: 'profile' })"
                method="post"
                disable-while-processing
                class="mt-4 space-y-2"
            >
                <p class="text-muted text-sm">Your email address is unverified.</p>
                <UButton
                    type="submit"
                    label="Resend verification email"
                    color="neutral"
                    variant="soft"
                    size="sm"
                    :loading="processing"
                    :disabled="processing"
                />
            </Form>
        </UCard>
    </SettingsLayout>
</template>
