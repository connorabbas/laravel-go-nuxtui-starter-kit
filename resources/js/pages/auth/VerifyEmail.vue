<script setup lang="ts">
import { Form } from '@inertiajs/vue3'

import AuthLayout from '@/layouts/Auth.vue'
import type { VerifyEmailPage } from '@/types/generated'
import { route } from '@/utils/route'

defineProps<VerifyEmailPage>()
</script>

<template>
    <AuthLayout>
        <div class="space-y-6">
            <div class="space-y-1 text-center">
                <h1 class="text-2xl font-semibold">Verify your email</h1>
                <p class="text-sm text-muted">
                    Check your inbox at
                    <strong class="break-all">{{ email }}</strong>
                    and click the verification link to continue.
                </p>
            </div>

            <div class="flex flex-wrap items-center gap-3">
                <Form
                    v-slot="{ processing }"
                    :action="route('verification.send')"
                    method="post"
                    disable-while-processing
                >
                    <UButton
                        type="submit"
                        :loading="processing"
                        :disabled="processing"
                        label="Resend verification email"
                    />
                </Form>

                <Form
                    v-slot="{ processing }"
                    :action="route('auth.logout')"
                    method="post"
                    disable-while-processing
                >
                    <UButton
                        type="submit"
                        color="neutral"
                        variant="soft"
                        :loading="processing"
                        :disabled="processing"
                        label="Log out"
                    />
                </Form>
            </div>
        </div>
    </AuthLayout>
</template>
