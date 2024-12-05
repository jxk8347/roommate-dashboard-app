<script setup lang="ts">
    import { ref, defineProps } from 'vue';

    class Message {
        id: number;
        sender: number;
        message: string;
        timestamp: string;

        constructor(id: number, sender: number, message: string, timestamp: string) {
            this.id = id;
            this.sender = sender;
            this.message = message;
            this.timestamp = timestamp;
        }
    }


    // Make users a prop
    const props = defineProps({
        users: Array,
    });

    let u = JSON.stringify(props.users);
    let users = JSON.parse(u)

    let xhr = new XMLHttpRequest();
    xhr.open('GET', 'http://localhost:8080/api/messages', false);
    xhr.send(null);
    let response = JSON.parse(xhr.responseText);

    console.log("response",response);


    let resp: Message[] = [];
    for (let i = 0; i < response.length; i++) {
        let message = new Message(response[i].id, response[i].sender, response[i].message, response[i].timestamp);
        resp.push(message);
    }

    let messages = ref(resp);
    let newMessage = ref("");

  
  // Send new message to the server and update the chat box
  const sendMessage = () => {
    if (newMessage.value.trim() === '') return; // Don't send empty messages

    // Find the sender ID
    let senderId = -1; // Default to -1 (invalid sender)

    for (let i = 0; i < users.length; i++) {
      if (users[i].name === 'John') { // Assuming 'John' is the current user. Replace as needed.
        senderId = users[i].id;
        break;
      }
    }

    // Prepare the new message
    const messageData = new Message(new Date().valueOf(), senderId, newMessage.value, new Date().toISOString());
    
    messages.value.push(messageData);

    // Post the message to the server
    fetch('http://localhost:8080/api/message', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(messageData),
    })
      .then((response) => response.json())
      .then((data) => {
        console.log('Message sent:', data);
        // Add the message to the local chat after successfully sending it
        messages.value.push(new Message(data.id, senderId, data.message, data.timestamp));
      })
      .catch((error) => {
        console.error('Error sending message:', error);
      });

    // Clear the input after sending
    newMessage.value = '';
  };
</script>

<template>
    <div class="flex-1 bg-white shadow rounded-lg p-6 flex flex-col">
      <h3 class="text-xl font-semibold text-gray-800 mb-4">Chat</h3>
      <div class="flex-1 overflow-y-auto border border-gray-300 rounded p-4 bg-gray-100 space-y-2">
        <div
          v-for="(message, index) in messages"
          :key="index"
          class="p-3 bg-white rounded shadow text-gray-800"
        >
        {{ message.message }}
        <div class="text-xs text-gray-500">{{ new Date(message.timestamp).toLocaleString() }}</div>
        </div>
      </div>
      <div class="mt-4 flex">
        <input
          v-model="newMessage"
          type="text"
          class="flex-1 border border-gray-300 rounded-l px-4 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500 text-black"
          placeholder="Type a message..."
          @keyup.enter="sendMessage"
        />
        <button
          class="bg-blue-600 text-black px-4 py-2 rounded-r hover:bg-blue-700"
          @click="sendMessage"
        >
          Send
        </button>
      </div>
    </div>
  </template>

  
  <style scoped>
  /* Optional styles for better UI */
  </style>