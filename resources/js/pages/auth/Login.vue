<script setup lang="ts">
import { Form, Link } from '@inertiajs/vue3'
import { ref } from 'vue'

import PasswordInput from '@/components/PasswordInput.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'
import { route } from '@/utils/route'

const password = ref('')
</script>

<template>
    <AuthLayout>
        <div class="space-y-6">
            <div class="space-y-1 text-center">
                <h1 class="text-2xl font-semibold">Welcome back</h1>
                <p class="text-sm text-muted">Sign in to your account to continue.</p>
            </div>

            <Form
                v-slot="{ errors, processing }"
                :action="route('auth.login.store')"
                method="post"
                disable-while-processing
                novalidate
                class="space-y-5"
                @finish="password = ''"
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
                        autocomplete="username"
                        autofocus
                        class="w-full"
                    />
                </UFormField>

                <UFormField
                    name="password"
                    label="Password"
                    required
                    :error="errors.password"
                >
                    <template #hint>
                        <Link
                            :href="route('auth.password.request')"
                            class="font-medium text-primary hover:underline"
                        >
                            Forgot password?
                        </Link>
                    </template>

                    <PasswordInput
                        v-model="password"
                        name="password"
                        label="Password"
                        autocomplete="current-password"
                    />
                </UFormField>

                <UFormField
                    name="remember"
                    :error="errors.remember"
                >
                    <UCheckbox
                        name="remember"
                        value="1"
                        label="Remember me"
                    />
                </UFormField>

                <UButton
                    type="submit"
                    block
                    :loading="processing"
                    :disabled="processing"
                    label="Log in"
                />
            </Form>

            <p class="text-center text-sm text-toned">
                Don't have an account?
                <Link
                    :href="route('auth.register.create')"
                    class="font-medium text-primary hover:underline"
                >
                    Create one
                </Link>
            </p>
        </div>
    </AuthLayout>
</template>
