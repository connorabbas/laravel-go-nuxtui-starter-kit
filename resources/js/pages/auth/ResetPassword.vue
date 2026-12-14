<script setup lang="ts">
import { Form, Link } from '@inertiajs/vue3'
import { ref } from 'vue'

import PasswordInput from '@/components/PasswordInput.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'
import type { ResetPasswordPage } from '@/types/generated'
import { route } from '@/utils/route'

defineProps<ResetPasswordPage>()

const password = ref('')
const passwordConfirmation = ref('')

function clearPasswords() {
    password.value = ''
    passwordConfirmation.value = ''
}
</script>

<template>
    <AuthLayout>
        <div
            v-if="reset"
            class="space-y-6"
        >
            <div class="space-y-1 text-center">
                <h1 class="text-2xl font-semibold">Set a new password</h1>
                <p class="text-sm text-muted">Choose a secure password for your account.</p>
            </div>

            <Form
                v-slot="{ errors, processing }"
                :action="route('auth.password.update')"
                method="post"
                replace
                disable-while-processing
                novalidate
                class="space-y-5"
                @finish="clearPasswords"
            >
                <input
                    type="hidden"
                    name="token"
                    :value="reset.token"
                />

                <UFormField
                    name="email"
                    label="Email address"
                    required
                    :error="errors.email || errors.token"
                >
                    <UInput
                        name="email"
                        type="email"
                        :model-value="reset.email"
                        autocomplete="username"
                        readonly
                        class="w-full"
                    />
                </UFormField>

                <UFormField
                    name="password"
                    label="Password"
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
                        label="Confirm new password"
                        autocomplete="new-password"
                    />
                </UFormField>

                <UButton
                    type="submit"
                    block
                    :loading="processing"
                    :disabled="processing"
                    label="Reset password"
                />
            </Form>
        </div>

        <div
            v-else
            class="space-y-5 text-center"
        >
            <div class="space-y-1">
                <h1 class="text-2xl font-semibold">Reset link unavailable</h1>
                <p class="text-sm text-muted">This password reset link is invalid, expired, or already used.</p>
            </div>

            <Link
                :href="route('auth.password.request')"
                replace
                class="text-sm font-medium text-primary hover:underline"
            >
                Request a new reset link
            </Link>
        </div>
    </AuthLayout>
</template>
