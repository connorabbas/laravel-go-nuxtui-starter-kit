<script setup lang="ts">
import { Form } from '@inertiajs/vue3'
import { computed, ref } from 'vue'

import AuthLayout from '@/layouts/Auth.vue'
import { route } from '@/utils/route'

const usingRecoveryCode = ref(false)
const authenticationCode = ref<(number | undefined)[]>([])
const recoveryCode = ref('')
const code = computed(() => (usingRecoveryCode.value ? recoveryCode.value : authenticationCode.value.join('')))

function clearCode() {
    authenticationCode.value = []
    recoveryCode.value = ''
}

function toggleChallengeType(clearErrors: () => void) {
    usingRecoveryCode.value = !usingRecoveryCode.value
    clearCode()
    clearErrors()
}
</script>

<template>
    <AuthLayout>
        <div class="space-y-6">
            <div class="space-y-1 text-center">
                <h1 class="text-2xl font-semibold">
                    {{ usingRecoveryCode ? 'Use a recovery code' : 'Two-factor challenge' }}
                </h1>
                <p class="text-muted text-sm">
                    {{
                        usingRecoveryCode
                            ? 'Enter one of your recovery codes to continue.'
                            : 'Enter the code from your authenticator application.'
                    }}
                </p>
            </div>

            <Form
                v-slot="{ errors, processing, clearErrors }"
                :action="route('two-factor.login.store')"
                :transform="() => ({ code })"
                method="post"
                class="space-y-5"
                disable-while-processing
                @finish="clearCode"
            >
                <UFormField
                    v-if="!usingRecoveryCode"
                    name="code"
                    required
                    :error="errors.code"
                >
                    <div class="flex justify-center">
                        <UPinInput
                            id="code"
                            v-model="authenticationCode"
                            aria-label="Authentication code"
                            :ui="{ root: 'w-auto justify-center' }"
                            :disabled="processing"
                            :highlight="Boolean(errors.code)"
                            :color="errors.code ? 'error' : 'primary'"
                            :length="6"
                            size="xl"
                            type="number"
                            autofocus
                            otp
                            required
                        />
                    </div>
                </UFormField>

                <UFormField
                    v-else
                    name="code"
                    label="Recovery code"
                    required
                    :error="errors.code"
                >
                    <UInput
                        id="code"
                        v-model="recoveryCode"
                        type="text"
                        autocomplete="one-time-code"
                        autofocus
                        class="w-full"
                    />
                </UFormField>

                <UButton
                    type="submit"
                    block
                    :loading="processing"
                    :disabled="processing || (usingRecoveryCode ? !code.trim() : code.length !== 6)"
                >
                    Continue
                </UButton>

                <UButton
                    type="button"
                    color="neutral"
                    variant="soft"
                    @click="toggleChallengeType(clearErrors)"
                >
                    {{ usingRecoveryCode ? 'Use an authentication code' : 'Use a recovery code' }}
                </UButton>
            </Form>
        </div>
    </AuthLayout>
</template>
