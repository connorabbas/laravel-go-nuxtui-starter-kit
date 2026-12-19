import { afterAll, expect, test } from 'vite-plus/test'
import { route, routes as generatedRoutes, type RouteArguments } from '../../resources/js/utils/route'

const routes = {
    home: { path: '/', methods: ['GET', 'HEAD'] },
    'archive.show': { path: '/archive/{year}/{month?}/{day?}', methods: ['GET', 'HEAD'] },
    'locale.show': { path: '/{locale?}', methods: ['GET', 'HEAD'] },
} as const

Object.assign(generatedRoutes, {
    'archive.show': routes['archive.show'],
    'locale.show': routes['locale.show'],
})
afterAll(() => {
    Reflect.deleteProperty(generatedRoutes, 'archive.show')
    Reflect.deleteProperty(generatedRoutes, 'locale.show')
})

const fixtureRoute = route as unknown as (...args: RouteArguments<typeof routes>) => string

test('builds relative paths and encodes each parameter as one segment', () => {
    expect(route('home')).toBe('/')
    expect(fixtureRoute('locale.show')).toBe('/')
    expect(fixtureRoute('archive.show', { year: '2026' })).toBe('/archive/2026')
    expect(fixtureRoute('archive.show', { year: '2026', month: '12', day: '11' })).toBe('/archive/2026/12/11')
    expect(fixtureRoute('archive.show', { year: 'a/b é?#' })).toBe('/archive/a%2Fb%20%C3%A9%3F%23')
})

test('serializes query values without mixing them with path parameters', () => {
    expect(route('home', undefined, { tag: ['go', 'nuxt ui'], page: 0, active: false, skip: null })).toBe(
        '/?tag=go&tag=nuxt+ui&page=0&active=false',
    )
})

test('rejects invalid route names and parameter values', () => {
    // @ts-expect-error Unknown names must fail typechecking.
    expect(() => route('constructor')).toThrow(/unknown route/i)
    // @ts-expect-error The required year cannot be omitted.
    expect(() => fixtureRoute('archive.show')).toThrow(/invalid parameter "year"/i)
    // @ts-expect-error The day cannot be supplied without the month.
    expect(() => fixtureRoute('archive.show', { year: '2026', day: '11' })).toThrow(/cannot skip/i)
    for (const year of ['', '.', '..']) {
        expect(() => fixtureRoute('archive.show', { year })).toThrow(/invalid parameter "year"/i)
    }
})
