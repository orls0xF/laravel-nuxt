# Authentication

Your Nuxt pages and your Laravel routes share one origin, so Laravel's session cookie works as is. Sign-in works the way it always does in Laravel. This guide covers the Nuxt side: keeping track of the signed-in user and deciding which pages to show.

It assumes your Laravel app already has the usual session routes, for example:

- `POST /api/login` and `POST /api/logout`;
- `GET /api/user`, which returns the signed-in user, or `null` for a guest.

Keep them under a path like `/api`, so that `/login` stays free for the Nuxt page with the form.

## The composable

`app/composables/useAuth.ts` keeps the user in shared state, so it's fetched once however many components use it:

```ts
type User = { id: number, name: string, email: string }

export function useAuth() {
  const user = useState<User | null>('auth:user', () => null)
  const resolved = useState('auth:resolved', () => false)

  async function refresh() {
    user.value = await $fetch<User | null>('/api/user')
    resolved.value = true
  }

  async function signIn(body: { email: string, password: string }) {
    await $fetch('/api/login', { method: 'POST', body })
    await refresh()
  }

  async function signOut() {
    await $fetch('/api/logout', { method: 'POST' })
    user.value = null
    await navigateTo('/login')
  }

  return { user, loggedIn: computed(() => user.value !== null), resolved, refresh, signIn, signOut }
}
```

Change the `User` type to match what your `/api/user` returns.

## Protecting pages

Two route middleware do the work: `auth` keeps guests out of the app, and `guest` keeps signed-in users away from the login page.

```ts
// app/middleware/auth.ts
export default defineNuxtRouteMiddleware(async () => {
  // Only in the browser: at build time there is no visitor to check
  if (import.meta.server) return

  const { loggedIn, resolved, refresh } = useAuth()
  if (!resolved.value) await refresh()
  if (!loggedIn.value) return navigateTo('/login')
})
```

`app/middleware/guest.ts` is the same, except that its last line is `if (loggedIn.value) return navigateTo('/dashboard')`.

Then name them in `routeRules`, next to `ssr: false`:

```ts
// nuxt.config.ts
routeRules: {
  '/dashboard/**': { ssr: false, appMiddleware: 'auth' },
  '/login': { ssr: false, appMiddleware: 'guest' },
},
```

The login page is rendered in the browser too, so a signed-in user never sees the form.

The middleware only decides which pages to show. Laravel still has to check the session on every route that returns private data. If you also want Laravel to refuse the pages themselves to guests, see [Routing pages yourself](routing.md#routing-pages-yourself).

## CSRF

Over HTTPS, and on `localhost` or `127.0.0.1`, a `POST` from your pages needs no CSRF token. Over plain HTTP on another host, such as `http://my-app.test`, it does. Nuxt's pages don't set the `XSRF-TOKEN` cookie, because the package serves them outside the `web` group, so call a `web` route first (`/api/user` is enough). Then send the cookie's value, URL-decoded, in an `X-XSRF-TOKEN` header.
