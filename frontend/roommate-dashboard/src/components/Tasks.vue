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

    // TODO: Replace this with the actual tasks from the database from the response above000000000000000000000000000000000000000000000----

    /*
    let tasks = ref([
    {
        id: 0,
        task_name: "Clean the kitchen",
        urgency: "High",
        due_date: "2024-11-01",
        completed: false,
    },
    {
        id: 1,
        task_name: "Take out the trash",
        urgency: "Medium",
        due_date: "2024-11-02",
        completed: false,
    },
    {
        id: 2,
        task_name: "Vacuum the living room",
        urgency: "Low",
        due_date: "2024-11-03",
        completed: false,
    },
    ])*/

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

            // Update the task in the database
            // TODO: Fix this because I think CORS is blocking it
            /*let xhr = new XMLHttpRequest();
            xhr.open('POST', 'http://localhost:8080/api/tasks/' + index, false);
            xhr.setRequestHeader('Content-Type', 'application/json');
            xhr.send(JSON.stringify(task));*/
        }
    }

    let newTaskName = ref('');
    let newTaskPriority = ref('Low');
    let newTaskAssignee = ref('');
    let newTaskDate = ref(new Date().toISOString());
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
  <button @click="tasks.push({ id: tasks.length, task_name: newTaskName, urgency: newTaskPriority, due_date: newTaskDate, completed: false })">Add task</button>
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