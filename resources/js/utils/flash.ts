import type { FlashTone } from '@/types/generated'

export const flashPresentationByTone = {
    success: { color: 'success', icon: 'i-lucide-circle-check', title: 'Success' },
    info: { color: 'info', icon: 'i-lucide-info', title: 'Info' },
    warning: { color: 'warning', icon: 'i-lucide-triangle-alert', title: 'Warning' },
    error: { color: 'error', icon: 'i-lucide-circle-x', title: 'Error' },
} as const satisfies Record<FlashTone, { color: FlashTone; icon: string; title: string }>
