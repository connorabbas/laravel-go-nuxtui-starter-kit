import { router, usePage } from '@inertiajs/vue3'
import type { DropdownMenuItem, NavigationMenuItem } from '@nuxt/ui'
import { computed } from 'vue'

import { route } from '@/utils/route'

export function useAppLayout() {
    const page = usePage()
    const currentRoute = computed(() => page.props.currentRouteName)
    const user = computed(() => page.props.auth.user)

    const navMenuItems = computed<NavigationMenuItem[][]>(() => [
        [
            {
                label: 'Dashboard',
                icon: 'i-lucide-layout-dashboard',
                to: route('dashboard'),
                active: currentRoute.value === 'dashboard',
            },
        ],
        [
            {
                label: 'Laravel for Go Docs',
                icon: 'i-lucide-book-open',
                to: 'https://laravel.com/go/docs',
                target: '_blank',
                external: true,
            },
            {
                label: 'Nuxt UI Docs',
                icon: 'i-lucide-book-open',
                to: 'https://ui.nuxt.com/',
                target: '_blank',
                external: true,
            },
        ],
    ])

    const userMenuItems: DropdownMenuItem[][] = [
        [{ label: 'Settings', icon: 'i-lucide-settings', to: route('settings') }],
        [
            {
                label: 'Log out',
                icon: 'i-lucide-log-out',
                onSelect: () => router.post(route('auth.logout')),
            },
        ],
    ]

    return { currentRoute, navMenuItems, userMenuItems, user }
}
