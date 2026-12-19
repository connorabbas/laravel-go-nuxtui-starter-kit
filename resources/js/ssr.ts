import type { Page } from '@inertiajs/core'
import { createInertiaApp } from '@inertiajs/vue3'
import createServer from '@inertiajs/vue3/server'
import ui from '@nuxt/ui/vue-plugin'
import { createHead, renderSSRHead } from '@unhead/vue/server'
import { resolvePageComponent } from 'laravel-vite-plugin/inertia-helpers'
import { createSSRApp, h } from 'vue'
import type { DefineComponent } from 'vue'
import { renderToString } from 'vue/server-renderer'
import AppRoot from './components/AppRoot.vue'

function render(page: Page) {
    const head = createHead()
    return createInertiaApp({
        page,
        render: renderToString,
        serverHead: true,
        resolve: (name) =>
            resolvePageComponent(`./pages/${name}.vue`, import.meta.glob<DefineComponent>('./pages/**/*.vue')),
        setup: ({ App, props, plugin }) =>
            createSSRApp({
                render: () => h(AppRoot, {}, { default: () => h(App, props) }),
            })
                .use(plugin)
                .use(head)
                .use(ui),
    }).then((response) => {
        const payload = renderSSRHead(head)
        response.head.push(payload.headTags)
        return response
    })
}

if (import.meta.env.PROD) {
    createServer(render)
}

export default render
