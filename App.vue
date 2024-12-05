<script setup lang="ts">

  import Tasks from './components/Tasks.vue';
  import ChatBox from './components/ChatBox.vue';

  let username = "";

  var xmlHTTP = new XMLHttpRequest();
  xmlHTTP.open('GET', 'http://localhost:8080/api/users', false);
  xmlHTTP.send(null);
  var response = JSON.parse(xmlHTTP.responseText);

  console.log(response[0])

  username = response[0].name; // TODO: Make this not just the first user in the database (AUTH)


</script>

<template>
<div class="min-h-screen bg-black flex flex-col items-center">
    <!-- Header -->
    <header class="bg-blue-600 text-white w-full py-4 shadow rounded-sm p-2">
      <h1 class="text-center text-2xl font-bold">Welcome to Your Dashboard</h1>
      <!-- Login Button -->
      <button
          class="mt-4 px-6 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 justify-end"
        >
          Login
        </button>
    </header>
    

    <!-- Introduction Section -->
    <section class="mt-6 p-4 w-full max-w-screen-lg">
      <div class="bg-white shadow rounded-lg p-6 text-center">
        <p class="text-gray-600 mt-2">
          Hello, <span class="text-blue-600 font-bold">{{ username }}</span>! Welcome back to your dashboard.
        </p>
      </div>
    </section>

    <!-- Main Content Section -->
    <section class="mt-6 w-full max-w-screen-lg">
      <div class="flex gap-6">
        <!-- Tasks Component -->
        <Tasks :users="response" />
        <!-- Chat Component -->
        <ChatBox :users="response"/>
      </div>
    </section>

    <!-- Footer -->
    <footer class="mt-10 w-full text-center py-4 text-gray-600">
      &copy; 2024 Dashboard Inc.
    </footer>
  </div>
</template>

<style scoped>

</style>
