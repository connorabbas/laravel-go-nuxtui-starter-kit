<script setup lang="ts">
import { Form, Link } from '@inertiajs/vue3'
import { ref } from 'vue'

import PasswordInput from '@/components/PasswordInput.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'
import { route } from '@/utils/route'

const password = ref('')
const passwordConfirmation = ref('')

function clearPasswords() {
    password.value = ''
    passwordConfirmation.value = ''
}
</script>

<template>
    <AuthLayout>
        <div class="space-y-6">
            <div class="space-y-1 text-center">
                <h1 class="text-2xl font-semibold">Create an account</h1>
                <p class="text-sm text-muted">Enter your details below to create your account</p>
            </div>

            <Form
                v-slot="{ errors, processing }"
                :action="route('auth.register.store')"
                method="post"
                disable-while-processing
                novalidate
                class="space-y-5"
                @finish="clearPasswords"
            >
                <UFormField
                    name="name"
                    label="Name"
                    required
                    :error="errors.name"
                >
                    <UInput
                        name="name"
                        placeholder="Full name"
                        autocomplete="name"
                        autofocus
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
                        name="email"
                        type="email"
                        placeholder="email@example.com"
                        autocomplete="username"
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
                        label="Password"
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

                <UButton
                    type="submit"
                    block
                    :loading="processing"
                    :disabled="processing"
                    label="Create account"
                />
            </Form>

            <p class="text-center text-sm text-toned">
                Already registered?
                <Link
                    :href="route('auth.login.create')"
                    class="font-medium text-primary hover:underline"
                >
                    Log in
                </Link>
            </p>
        </div>
    </AuthLayout>
</template>
