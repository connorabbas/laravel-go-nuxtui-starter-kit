<script setup lang="ts">
import { Form } from '@inertiajs/vue3'
import { ref } from 'vue'

import PasswordInput from '@/components/PasswordInput.vue'
import AuthLayout from '@/layouts/Auth.vue'
import { route } from '@/utils/route'

const password = ref('')
</script>

<template>
    <AuthLayout>
        <div class="space-y-6">
            <div class="space-y-1 text-center">
                <h1 class="text-2xl font-semibold">Confirm your password</h1>
                <p class="text-muted text-sm">This is a secure area. Please confirm your password to continue.</p>
            </div>

            <Form
                v-slot="{ errors, processing }"
                :action="route('password.confirm.store')"
                method="post"
                class="space-y-5"
                disable-while-processing
                @finish="password = ''"
            >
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
                        autocomplete="current-password"
                        autofocus
                    />
                </UFormField>

                <UButton
                    type="submit"
                    block
                    :loading="processing"
                    :disabled="processing"
                >
                    Confirm password
                </UButton>
            </Form>
        </div>
    </AuthLayout>
</template>
