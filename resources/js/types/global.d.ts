import type { AuthProps, Flash } from './generated'

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string
            auth: AuthProps
            currentRouteName: string | null
            [key: string]: unknown
        }
        flashDataType: {
            message?: Flash
        }
    }
}
