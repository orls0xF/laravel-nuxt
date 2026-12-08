<script setup lang="ts">
// The same data on every setup: from Laravel's route, or from Nitro's server route
const { data } = await useFetch<{ message: string, items: { id: number, name: string }[] }>('/api/hello')
</script>

<template>
  <main>
    <h1>{{ data?.message }}</h1>
    <ul>
      <li v-for="item in data?.items" :key="item.id">{{ item.name }}</li>
    </ul>
  </main>
</template>
