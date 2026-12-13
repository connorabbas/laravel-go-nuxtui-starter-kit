import { routes } from './routes.generated'

type RouteName = keyof typeof routes
type QueryValue = string | number | boolean
type Query = Record<string, QueryValue | readonly QueryValue[] | null | undefined>

type KeysOf<Options> = Options extends unknown ? keyof Options : never
type NoParams = Record<never, never>

type SegmentParams<Segment extends string, Rest> = Segment extends `{${infer Name}?}`
    ? Partial<Record<Name | KeysOf<Rest>, never>> | (Record<Name, string> & Rest)
    : Segment extends `{${infer Name}}`
      ? Record<Name, string> & Rest
      : Rest

type PathParams<Path extends string> = Path extends `${infer Segment}/${infer Rest}`
    ? SegmentParams<Segment, PathParams<Rest>>
    : SegmentParams<Path, NoParams>

type RouteParams<Params> =
    KeysOf<Params> extends never
        ? [params?: undefined, query?: Query]
        : NoParams extends Params
          ? [params?: Params, query?: Query]
          : [params: Params, query?: Query]

export type RouteArguments<Table extends Record<string, { path: string }>> = {
    [Name in keyof Table]: [name: Name, ...RouteParams<PathParams<Table[Name]['path']>>]
}[keyof Table]

export function route(...args: RouteArguments<typeof routes>): string
export function route(name: RouteName, params?: Record<string, string | undefined>, query?: Query): string {
    if (!Object.hasOwn(routes, name)) {
        throw new Error(`Unknown route "${name}"`)
    }

    const segments: string[] = []
    let omitted = false
    for (const segment of routes[name].path.slice(1).split('/')) {
        if (!segment.startsWith('{')) {
            segments.push(segment)
            continue
        }

        const optional = segment.endsWith('?}')
        const key = segment.slice(1, optional ? -2 : -1)
        const value = params && Object.hasOwn(params, key) ? params[key] : undefined
        if (optional && value === undefined) {
            omitted = true
            continue
        }
        if (omitted) {
            throw new Error(`Route "${name}" cannot skip optional parameters before "${key}"`)
        }
        if (typeof value !== 'string' || value === '' || value === '.' || value === '..') {
            throw new Error(`Invalid parameter "${key}" for route "${name}"`)
        }

        segments.push(encodeURIComponent(value))
    }

    const search = new URLSearchParams()
    for (const [key, value] of Object.entries(query ?? {})) {
        if (value == null) continue
        if (Array.isArray(value)) {
            for (const item of value) search.append(key, String(item))
        } else {
            search.append(key, String(value))
        }
    }

    const path = `/${segments.join('/')}`
    return search.size ? `${path}?${search}` : path
}
