import inertia from '@inertiajs/vite'
import ui from '@nuxt/ui/vite'
import vue from '@vitejs/plugin-vue'
import laravel from 'laravel-vite-plugin'
import { defineConfig, lazyPlugins, loadEnv } from 'vite-plus'

const generatedTypes = [
    'auto-imports.d.ts',
    'components.d.ts',
    'resources/js/types/nuxt-ui.d.ts',
    'resources/js/types/generated.d.ts',
    'resources/js/utils/route.ts',
]

export default defineConfig(({ mode, isSsrBuild }) => {
    // https://vite.dev/config/#using-environment-variables-in-config
    const env = loadEnv(mode, process.cwd(), '')
    const devPort = env.VITE_APP_PORT ? Number(env.VITE_APP_PORT) : 5173
    const devServerUrl = env.VITE_DEV_SERVER_URL ? new URL(env.VITE_DEV_SERVER_URL) : undefined

    return {
        lint: {
            ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', ...generatedTypes],
            options: { denyWarnings: true, typeAware: true, typeCheck: true },
        },
        fmt: {
            printWidth: 120,
            tabWidth: 4,
            singleQuote: true,
            semi: false,
            singleAttributePerLine: true,
            htmlWhitespaceSensitivity: 'ignore',
            ignorePatterns: [
                '**/*.md',
                'resources/views/**',
                'docker-compose*.yml',
                '.devcontainer/**',
                ...generatedTypes,
            ],
        },
        plugins: lazyPlugins(() => [
            laravel({
                input: ['resources/css/app.css', 'resources/js/app.ts'],
                ssr: 'resources/js/ssr.ts',
                refresh: false,
                detectTls: false,
            }),
            inertia(),
            vue({
                template: {
                    transformAssetUrls: {
                        base: null,
                        includeAbsolute: false,
                    },
                },
            }),
            ui({
                router: 'inertia',
                autoImport: false,
                icon: {
                    clientBundle: {
                        icons: ['simple-icons:github', 'simple-icons:laravel'],
                        scan: {
                            globInclude: ['resources/js/**/*.{vue,ts,js}'],
                        },
                    },
                },
                components: {
                    dts: 'resources/js/types/nuxt-ui.d.ts',
                },
                ui: {
                    colors: {
                        primary: 'sky',
                        neutral: 'mist',
                    },
                    button: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    badge: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    input: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    select: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    textarea: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    selectMenu: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    inputMenu: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    inputNumber: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    inputTags: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    inputDate: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    inputTime: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                    pinInput: {
                        defaultVariants: {
                            variant: 'soft',
                        },
                    },
                },
            }),
        ]),
        // Nuxt UI's standalone aliases must resolve through Vite in dev SSR too.
        ssr: { noExternal: isSsrBuild ? true : ['@nuxt/ui'] },
        server: {
            port: devPort,
            strictPort: true,
            host: devServerUrl ? '0.0.0.0' : 'localhost',
            origin: devServerUrl?.origin,
            allowedHosts: devServerUrl ? [devServerUrl.hostname] : undefined,
            cors: devServerUrl ? { origin: env.APP_URL } : undefined,
            watch: {
                ignored: ['**/storage/**'],
                usePolling: env.VITE_USE_POLLING === 'true',
            },
        },
        preview: {
            port: devPort,
        },
    }
})
