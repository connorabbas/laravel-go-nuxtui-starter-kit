<script setup lang="ts">
import { Form } from '@inertiajs/vue3'
import { ref } from 'vue'

import PasswordInput from '@/components/PasswordInput.vue'
import SettingsLayout from '@/layouts/Settings.vue'
import { route } from '@/utils/route'

const currentPassword = ref('')
const password = ref('')
const passwordConfirmation = ref('')

function clearPasswords() {
    currentPassword.value = ''
    password.value = ''
    passwordConfirmation.value = ''
}
</script>

<template>
    <SettingsLayout title="Password">
        <UCard
            :as="{ title: 'h2' }"
            title="Update password"
            description="Ensure your account is using a long, random password to stay secure"
            class="max-w-xl"
            variant="subtle"
        >
            <Form
                v-slot="{ errors, processing }"
                :action="route('settings.password.update')"
                method="put"
                disable-while-processing
                novalidate
                class="space-y-4"
                @finish="clearPasswords"
            >
                <UFormField
                    name="current_password"
                    label="Current password"
                    required
                    :error="errors.current_password"
                >
                    <PasswordInput
                        v-model="currentPassword"
                        name="current_password"
                        label="Current password"
                        autocomplete="current-password"
                    />
                </UFormField>

                <UFormField
                    name="password"
                    label="New password"
                    required
                    :error="errors.password"
                >
                    <PasswordInput
                        v-model="password"
                        name="password"
                        label="New password"
                        autocomplete="new-password"
                    />
                </UFormField>

                <UFormField
                    name="password_confirmation"
                    label="Confirm password"
                    required
                    :error="errors.password_confirmation"
                >
                    <PasswordInput
                        v-model="passwordConfirmation"
                        name="password_confirmation"
                        label="Confirm password"
                        autocomplete="new-password"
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
        </UCard>
    </SettingsLayout>
</template>
