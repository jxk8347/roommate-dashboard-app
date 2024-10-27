<script setup lang="ts">
      

    import { ref } from 'vue';

    let tasks = ref([
    {
        id: 0,
        task_name: "Clean the kitchen",
        urgency: "High",
        due_date: "2021-10-01",
        completed: false,
    },
    {
        id: 1,
        task_name: "Take out the trash",
        urgency: "Medium",
        due_date: "2021-10-02",
        completed: false,
    },
    {
        id: 2,
        task_name: "Vacuum the living room",
        urgency: "Low",
        due_date: "2021-10-03",
        completed: false,
    },
    ])

    const completeTask = (index: number) => {
    // Find the task with the given index
    const task = tasks.value.find(task => task.id === index);
        if (task) {
            task.completed = true;
        }
    }
</script>

<template>
  <h2>Tasks</h2>
  <ul>
    <li v-for="task in tasks.filter(task => !task.completed)" :key="task.id">
      <button @click="completeTask(task.id)">Complete</button>
      <div>{{ task.task_name }}</div>
      <div :class="{ urgent: (task.urgency == 'high')}">{{ task.urgency }}</div>
      <div>{{ task.due_date }}</div>
    </li>
  </ul>
</template>

<style scoped>
.urgent {
  color: red;
}

.medium {
  color: orange;
}

.low {
  color: green;
}

</style>