<script setup lang="ts">
// Rendered in the browser (routeRules in nuxt.config.ts), so this fetch runs there
const { data } = await useFetch<{ message: string }>('/api/hello')
</script>

<template>
  <main>
    <h1>Dashboard</h1>
    <p>Data from Laravel: <strong id="message">{{ data?.message }}</strong></p>
  </main>
</template>
