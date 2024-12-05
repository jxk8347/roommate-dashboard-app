<script setup lang="ts">
    import { ref, defineProps } from 'vue';

    class Task {
        id: number;
        task_name: string;
        urgency: string;
        due_date: string;
        completed: boolean;

        constructor(id: number, task_name: string, urgency: string, due_date: string, completed: boolean) {
            this.id = id;
            this.task_name = task_name;
            this.urgency = urgency;
            this.due_date = due_date;
            this.completed = completed;
        }
    }

    //fetch("http://localhost:8080/api/message", {method: 'POST', headers: {"Content-Type": "application/json", "Access-Control-Allow-Origin": "*"}, body: `{ "id": 7, "sender": 1, "message": "test!", "timestamp": "2024/12/02" }`})

    // Make users a prop
    const props = defineProps({
        users: Array,
    });

    let u = JSON.stringify(props.users);
    let userS = JSON.parse(u)

    let xhr = new XMLHttpRequest();
    xhr.open('GET', 'http://localhost:8080/api/tasks', false);
    xhr.send(null);
    let response = JSON.parse(xhr.responseText);

    console.log("response",response);

    let resp: Task[] = [];

    for (let i = 0; i < response.length; i++) {
        let task = new Task(response[i].id, response[i].task_name, response[i].urgency, response[i].due_date, response[i].completed);
        resp.push(task);
    }

    let tasks = ref(resp);

    const completeTask = (index: number) => {
      // Find the task with the given index
      const task = tasks.value.find(task => task.id === index);
      if (task) {
        task.completed = true;

        fetch('http://localhost:8080/api/task', {
          method: 'DELETE',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify(task),
        })
      }
    };

    let newTaskName = ref('');
    let newTaskPriority = ref('Low');
    let newTaskAssignee = ref('');
    let newTaskDate = ref(new Date().toISOString());

    const addTask = () => {
      tasks.value.push(new Task(tasks.value.length, newTaskName.value, newTaskPriority.value, newTaskDate.value, false));

      fetch('http://localhost:8080/api/task', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          task_name: newTaskName.value,
          urgency: newTaskPriority.value,
          due_date: newTaskDate.value,
          completed: false,
        }),
      });
    };
</script>

<template>
  <h2>Tasks</h2>

  <h3>Add task</h3>
  <input type="text" v-model="newTaskName" placeholder="Task name" />
  <!--Dropdown menu for the group members-->
  <select v-model="newTaskAssignee">
    <option v-for="user in userS" :key="user.id">{{ user.name }}</option>
  </select>
  <select v-model="newTaskPriority">
    <option>High</option>
    <option>Medium</option>
    <option>Low</option>
  </select>
  <input type="datetime-local" v-model="newTaskDate" />
  <button @click="addTask()">Add task</button>
   <!-- {{ newTaskName }} {{ newTaskPriority }} {{ newTaskDate }} -->
  <h3>My tasks</h3>
  <ul>
    <li v-for="task in tasks.filter(task => !task.completed)" :key="task.id">
      <div>{{ task.task_name }}</div>
      <div :class="{ urgent: (task.urgency == 'High')}">{{ task.urgency }}</div>
      <div>{{ new Date(task.due_date) }}</div>
      <button @click="completeTask(task.id)">Complete</button>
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