# Serving Nuxt under a prefix

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  app: { baseURL: '/app' },
})
```

```ini
# .env
NUXT_PREFIX=/app
```

Nuxt's `useFetch` and `$fetch` put `app.baseURL` before relative URLs, so `useFetch('/api/hello')` would call `/app/api/hello`. Call Laravel's routes with `{ baseURL: '/' }`:

```ts
const { data } = await useFetch('/api/hello', { baseURL: '/', server: false })
```
