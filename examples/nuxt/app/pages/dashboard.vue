<script setup lang="ts">
// Fetched in the browser: at build time there is no Laravel to ask
const { data, status } = await useFetch<{ message: string }>('/api/hello', { server: false })
</script>

<template>
  <main>
    <h1>Dashboard</h1>
    <p v-if="status !== 'success'">Loading…</p>
    <p v-else>Data from Laravel: <strong id="message">{{ data?.message }}</strong></p>
  </main>
</template>
