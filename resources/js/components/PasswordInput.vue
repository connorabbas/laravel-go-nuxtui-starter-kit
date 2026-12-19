<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{
    name: string
    label: string
    autocomplete: 'current-password' | 'new-password'
}>()

const visible = ref(false)
const value = defineModel<string>({ required: true })

watch(value, (password) => {
    if (!password) visible.value = false
})
</script>

<template>
    <UInput
        :id="props.name"
        v-model="value"
        :name="props.name"
        :type="visible ? 'text' : 'password'"
        :placeholder="props.label"
        :autocomplete="props.autocomplete"
        :ui="{ trailing: 'pe-1' }"
        class="w-full"
    >
        <template #trailing>
            <UButton
                type="button"
                color="neutral"
                variant="link"
                size="sm"
                :icon="visible ? 'i-lucide-eye-off' : 'i-lucide-eye'"
                :aria-label="`${visible ? 'Hide' : 'Show'} ${props.label.toLowerCase()}`"
                :aria-controls="props.name"
                @click="visible = !visible"
            />
        </template>
    </UInput>
</template>
