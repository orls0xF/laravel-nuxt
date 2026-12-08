// One app, built three ways (see ../README.md):
// - for Laravel: `nuxt generate` with ssr: false, served by laravel-nuxt
// - for Nitro, SPA: `nuxt build` with ssr: false, served by node .output-spa/server
// - for Nitro, SSR: `nuxt build` with ssr: true, served by node .output-ssr/server
// BENCH_CLUSTER=1 builds the Nitro setups with the node-cluster preset, one Node process per core.
const nitro = process.env.BENCH_TARGET === 'node'
const ssr = process.env.BENCH_RENDER === 'ssr'
const cluster = process.env.BENCH_CLUSTER === '1'

export default defineNuxtConfig({
  // laravel-nuxt stops `nuxt build`, so the Nitro builds leave it out
  modules: nitro ? [] : ['@orls0xf/laravel-nuxt'],
  ssr,
  nitro: nitro
    ? {
        preset: cluster ? 'node-cluster' : 'node-server',
        output: { dir: `.output-${ssr ? 'ssr' : 'spa'}${cluster ? '-cluster' : ''}` },
      }
    : {},
  compatibilityDate: '2025-07-15',
})
