<script setup lang="ts">
  import Tasks from '@/components/Tasks.vue';


  let username = "John"; // Temporarily hardcoded

</script>

<template>
  <h1>Roommate Dashboard</h1>
  <p>Welcome, {{ username }}</p>

  <Tasks />


</template>

<style scoped>

</style>
