<script setup lang="ts">
import { Form, Link } from '@inertiajs/vue3'

import AuthLayout from '@/layouts/AuthLayout.vue'
import { route } from '@/utils/route'
</script>

<template>
    <AuthLayout>
        <div class="space-y-6">
            <div class="space-y-1 text-center">
                <h1 class="text-2xl font-semibold">Forgot your password?</h1>
                <p class="text-sm text-muted">Enter your email and we will send you a reset link.</p>
            </div>

            <Form
                v-slot="{ errors, processing }"
                :action="route('auth.password.email')"
                method="post"
                disable-while-processing
                novalidate
                class="space-y-5"
            >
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
                        autocomplete="email"
                        autofocus
                        class="w-full"
                    />
                </UFormField>

                <UButton
                    type="submit"
                    block
                    :loading="processing"
                    :disabled="processing"
                    label="Email password reset link"
                />
            </Form>

            <p class="text-center text-sm text-toned">
                Remembered your password?
                <Link
                    :href="route('auth.login.create')"
                    class="font-medium text-primary hover:underline"
                >
                    Back to login
                </Link>
            </p>
        </div>
    </AuthLayout>
</template>
