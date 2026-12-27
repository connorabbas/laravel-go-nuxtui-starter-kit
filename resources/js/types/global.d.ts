import type { AuthProps, Flash, TwoFactorSetup } from './generated'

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
            twoFactorSetup?: TwoFactorSetup
            twoFactorRecoveryCodes?: string[]
        }
    }
}
