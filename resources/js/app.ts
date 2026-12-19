import '../css/app.css'
import { createInertiaApp } from '@inertiajs/vue3'
import ui from '@nuxt/ui/vue-plugin'
import { createApp, createSSRApp, h } from 'vue'
import AppRoot from './components/AppRoot.vue'

void createInertiaApp({
    serverHead: true,
    progress: { color: 'var(--ui-primary)' },
    setup({ el, App, props, plugin }) {
        const app =
            el === null || el.hasAttribute('data-server-rendered')
                ? createSSRApp({
                      render: () => h(AppRoot, {}, { default: () => h(App, props) }),
                  })
                : createApp({
                      render: () => h(AppRoot, {}, { default: () => h(App, props) }),
                  })

        app.use(plugin)
        app.use(ui)

        if (el !== null) {
            app.mount(el)
        }

        return app
    },
})
