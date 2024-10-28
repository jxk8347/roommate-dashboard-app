<script setup lang="ts">
  import Tasks from '@/components/Tasks.vue';


  let username = "API error"; // Default value

  var xmlHTTP = new XMLHttpRequest();
  xmlHTTP.open('GET', 'http://localhost:8080/api/users', false);
  xmlHTTP.send(null);
  var response = JSON.parse(xmlHTTP.responseText);

  console.log(response[0])

  username = response[0].name; // TODO: Make this not just the first user in the database (AUTH)

</script>

<template>
  <h1>Roommate Dashboard</h1>
  <p>Welcome, {{ username }}</p>

  <Tasks :users="response" />


</template>

<style scoped>

</style>
