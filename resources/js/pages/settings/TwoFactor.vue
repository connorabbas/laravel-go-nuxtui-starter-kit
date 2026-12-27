<script setup lang="ts">
import { Form, router, usePage } from '@inertiajs/vue3'
import { useClipboard } from '@vueuse/core'
import { computed, ref, watch } from 'vue'

import SettingsLayout from '@/layouts/Settings.vue'
import type { TwoFactorPage } from '@/types/generated'
import { route } from '@/utils/route'

const props = defineProps<TwoFactorPage>()
const page = usePage()
const setup = computed(() => page.flash.twoFactorSetup)
const recoveryCodes = computed(() => page.flash.twoFactorRecoveryCodes)
const setupModalOpen = ref(false)
const confirmationCode = ref<(number | undefined)[]>([])
const code = computed(() => confirmationCode.value.join(''))
const { copy, copied, isSupported: clipboardSupported } = useClipboard({ legacy: true })

watch(setupModalOpen, (open) => {
    if (!open) confirmationCode.value = []
})

function openSetup() {
    if (setup.value) {
        setupModalOpen.value = true
    } else {
        router.reload({
            onSuccess: () => {
                setupModalOpen.value = Boolean(setup.value)
            },
        })
    }
}
</script>

<template>
    <SettingsLayout title="Two-factor authentication">
        <UCard
            :as="{ title: 'h2' }"
            title="Two-factor authentication"
            description="Manage your two-factor authentication settings"
            class="max-w-xl"
            variant="subtle"
        >
            <UBadge
                :color="props.twoFactorEnabled ? 'success' : 'error'"
                variant="subtle"
                class="mb-4"
            >
                {{ props.twoFactorEnabled ? 'Enabled' : 'Disabled' }}
            </UBadge>

            <p class="text-muted text-sm">
                {{
                    props.twoFactorEnabled
                        ? 'You will be prompted for a secure, random pin during login, which you can retrieve from the TOTP-supported application on your phone.'
                        : props.isConfirming
                          ? 'Setup is in progress. Confirm your authenticator code to finish enabling two-factor authentication.'
                          : 'When you enable two-factor authentication, you will be prompted for a secure pin during login. This pin can be retrieved from a TOTP-supported application on your phone.'
                }}
            </p>

            <div class="mt-4 flex flex-wrap items-center gap-3">
                <Form
                    v-if="!props.twoFactorEnabled && !props.isConfirming"
                    v-slot="{ processing }"
                    :action="route('two-factor.enable')"
                    method="post"
                    @success="openSetup"
                >
                    <UButton
                        type="submit"
                        :loading="processing"
                        :disabled="processing"
                    >
                        Enable 2FA
                    </UButton>
                </Form>

                <UButton
                    v-if="props.isConfirming"
                    type="button"
                    @click="openSetup"
                >
                    Continue setup
                </UButton>

                <Form
                    v-if="props.twoFactorEnabled || props.isConfirming"
                    v-slot="{ processing }"
                    :action="route('two-factor.disable')"
                    :transform="() => ({ cancelSetup: props.isConfirming })"
                    method="delete"
                    @success="setupModalOpen = false"
                >
                    <UButton
                        type="submit"
                        :color="props.twoFactorEnabled ? 'error' : 'neutral'"
                        :variant="props.twoFactorEnabled ? 'solid' : 'soft'"
                        :loading="processing"
                        :disabled="processing"
                    >
                        {{ props.twoFactorEnabled ? 'Disable 2FA' : 'Cancel setup' }}
                    </UButton>
                </Form>
            </div>
        </UCard>

        <UModal
            v-if="setup"
            v-model:open="setupModalOpen"
            title="Enable Two-Factor Authentication"
            description="To finish enabling two-factor authentication, scan the QR code or enter the setup code in your authenticator app"
            :ui="{ content: 'sm:max-w-md' }"
        >
            <template #body>
                <div class="grid w-full gap-5 text-center">
                    <div class="relative z-10 justify-self-center overflow-hidden rounded-lg border border-default p-3">
                        <img
                            :src="`data:image/svg+xml,${encodeURIComponent(setup.qrCode)}`"
                            alt="Authenticator setup QR code"
                            class="size-48"
                        />
                    </div>

                    <Form
                        v-if="setupModalOpen"
                        v-slot="{ errors, processing }"
                        :action="route('two-factor.confirm')"
                        :transform="() => ({ code })"
                        method="post"
                        class="grid w-full justify-items-center gap-3 text-center"
                        disable-while-processing
                        @finish="confirmationCode = []"
                        @success="setupModalOpen = false"
                    >
                        <UFormField
                            name="code"
                            :error="errors.code"
                        >
                            <UPinInput
                                id="code"
                                v-model="confirmationCode"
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
                        </UFormField>

                        <UButton
                            type="submit"
                            :loading="processing"
                            :disabled="processing || code.length !== 6"
                        >
                            Confirm two-factor
                        </UButton>
                    </Form>

                    <div class="w-full space-y-3 text-left">
                        <USeparator label="or, enter the code manually" />

                        <UFieldGroup
                            class="w-full"
                            size="xl"
                        >
                            <UInput
                                :model-value="setup.key"
                                aria-label="Setup key"
                                readonly
                                class="w-full font-mono"
                            />

                            <UButton
                                type="button"
                                color="neutral"
                                variant="subtle"
                                :icon="copied ? 'i-lucide-copy-check' : 'i-lucide-copy'"
                                :aria-label="copied ? 'Copied setup key' : 'Copy setup key'"
                                :disabled="!clipboardSupported"
                                @click="copy(setup.key)"
                            />
                        </UFieldGroup>
                    </div>
                </div>
            </template>
        </UModal>

        <UCard
            v-if="props.twoFactorEnabled"
            :as="{ title: 'h2' }"
            title="2FA recovery codes"
            description="Recovery codes let you regain access if you lose your 2FA device. Store them in a secure password manager."
            class="max-w-xl"
            variant="subtle"
        >
            <div
                v-if="recoveryCodes?.length"
                class="grid gap-2 rounded-lg border border-default p-4 sm:grid-cols-2"
            >
                <code
                    v-for="recoveryCode in recoveryCodes"
                    :key="recoveryCode"
                    class="text-sm"
                >
                    {{ recoveryCode }}
                </code>
            </div>
            <p
                v-else-if="recoveryCodes"
                class="text-muted text-sm"
            >
                You have no unused recovery codes.
            </p>

            <div class="mt-4 flex flex-wrap items-center gap-3">
                <Form
                    v-slot="{ processing }"
                    :action="route('two-factor.regenerate-recovery-codes')"
                    method="post"
                >
                    <UButton
                        type="submit"
                        :loading="processing"
                        :disabled="processing"
                    >
                        Regenerate codes
                    </UButton>
                </Form>
                <Form
                    v-if="!recoveryCodes"
                    v-slot="{ processing }"
                    :action="route('two-factor.reveal-recovery-codes')"
                    method="post"
                >
                    <UButton
                        type="submit"
                        color="neutral"
                        variant="soft"
                        :loading="processing"
                        :disabled="processing"
                    >
                        View recovery codes
                    </UButton>
                </Form>
            </div>
        </UCard>
    </SettingsLayout>
</template>
