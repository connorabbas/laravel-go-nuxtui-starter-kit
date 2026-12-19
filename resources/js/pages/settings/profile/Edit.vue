<script setup lang="ts">
import { Form } from '@inertiajs/vue3'
import { nextTick, ref } from 'vue'

import PasswordInput from '@/components/PasswordInput.vue'
import SettingsLayout from '@/layouts/Settings.vue'
import type { ProfilePage } from '@/types/generated'
import { route } from '@/utils/route'

const props = defineProps<ProfilePage>()
const name = ref(props.name)
const email = ref(props.email)
const deleteModalOpen = ref(false)
const deletePassword = ref('')
const deleting = ref(false)

async function refreshSavedValues() {
    await nextTick()
    name.value = props.name
    email.value = props.email
}

function clearDeletePassword() {
    deletePassword.value = ''
}

async function finishDeletion() {
    deleting.value = false
    clearDeletePassword()
    await nextTick()
    document.getElementById('delete-account-form')?.querySelector('input')?.focus()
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

        <UCard
            :as="{ title: 'h2' }"
            title="Delete account"
            description="Permanently delete your account"
            class="max-w-xl"
            variant="subtle"
        >
            <UAlert
                description="Please proceed with caution, this cannot be undone."
                color="error"
                variant="subtle"
            />

            <div class="mt-4 flex flex-wrap items-center gap-3">
                <UModal
                    v-model:open="deleteModalOpen"
                    title="Are you sure you want to delete your account?"
                    description="Enter your password to permanently delete your account."
                    :close="false"
                    :dismissible="!deleting"
                    :ui="{ footer: 'flex-wrap justify-end gap-3' }"
                    @update:open="clearDeletePassword"
                >
                    <UButton
                        type="button"
                        color="error"
                        label="Delete account"
                    />

                    <template #body>
                        <Form
                            v-if="deleteModalOpen"
                            id="delete-account-form"
                            v-slot="{ errors }"
                            :action="route('profile.destroy')"
                            method="delete"
                            disable-while-processing
                            novalidate
                            @start="deleting = true"
                            @finish="finishDeletion"
                        >
                            <UFormField
                                name="password"
                                label="Password"
                                required
                                :error="errors.password"
                            >
                                <PasswordInput
                                    v-model="deletePassword"
                                    name="password"
                                    label="Password"
                                    autocomplete="current-password"
                                />
                            </UFormField>
                        </Form>
                    </template>

                    <template #footer="{ close }">
                        <UButton
                            type="button"
                            color="neutral"
                            variant="soft"
                            label="Cancel"
                            :disabled="deleting"
                            @click="close"
                        />
                        <UButton
                            type="submit"
                            form="delete-account-form"
                            color="error"
                            label="Delete account"
                            :loading="deleting"
                            :disabled="deleting"
                        />
                    </template>
                </UModal>
            </div>
        </UCard>
    </SettingsLayout>
</template>
