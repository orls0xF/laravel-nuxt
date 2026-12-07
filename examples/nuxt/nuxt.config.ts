// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  // Rendered in the browser: at build time there is no Laravel to ask for its data
  routeRules: { '/dashboard/**': { ssr: false } },
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },
})
