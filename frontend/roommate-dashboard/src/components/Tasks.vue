<script setup lang="ts">
import { ref, defineProps } from 'vue';


class Task {
    id: number;
    task_name: string;
    urgency: string;
    due_date: string;
    completed: boolean;
    assignedTo: number;

    constructor(id: number, task_name: string, urgency: string, due_date: string, completed: boolean, assignedTo: number) {
        this.id = id;
        this.task_name = task_name;
        this.urgency = urgency;
        this.due_date = due_date;
        this.completed = completed;
        this.assignedTo = assignedTo
    }
}

//fetch("http://localhost:8080/api/message", {method: 'POST', headers: {"Content-Type": "application/json", "Access-Control-Allow-Origin": "*"}, body: `{ "id": 7, "sender": 1, "message": "test!", "timestamp": "2024/12/02" }`})

// Make users a prop
const props = defineProps({
    users: Array,
});

let u = JSON.stringify(props.users);
let users = JSON.parse(u)



let xhr = new XMLHttpRequest();
xhr.open('GET', 'http://localhost:8080/api/tasks', false);
xhr.send(null);
let response = JSON.parse(xhr.responseText);

if (response.length == 0) {
    response = []
}
console.log("response", response);


let resp: Task[] = [];
for (let i = 0; i < response.length; i++) {
    let task = new Task(response[i].id, response[i].task_name, response[i].urgency, response[i].due_date, response[i].completed, response[i].assignedTo);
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
let idToEdit = 0



const addTask = () => {
    let newAssigneeID = -1;
    for (let i = 0; i < users.length; i++) {
        if (newTaskAssignee.value == users[i].name) {
            newAssigneeID = users[i].id
        }
    }
    let task = new Task(tasks.value.length, newTaskName.value, newTaskPriority.value, newTaskDate.value, false, newAssigneeID)
    tasks.value.push(task);

    fetch('http://localhost:8080/api/task', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(task),
    });
};




// For editing the task
const editTask = (task: Task) => {
    newTaskName.value = task.task_name;
    newTaskPriority.value = task.urgency;
    newTaskDate.value = task.due_date;
    // newTaskAssignee.value = task.assignee; // You might need to modify this to match your data
    idToEdit = task.id; // Store the task id to identify which task we are editing
};

const updateTask = () => {
    const task = tasks.value.find(task => task.id === idToEdit);
    if (task) {
        task.task_name = newTaskName.value;
        task.urgency = newTaskPriority.value;
        task.due_date = newTaskDate.value;

        // PUT request to update the task on the backend
        fetch(`http://localhost:8080/api/task`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(new Task(task.id, newTaskName.value, newTaskPriority.value, newTaskDate.value, task.completed, task.assignedTo)),
        })
            .then(response => response.json())
            .then(updatedTask => {
                const index = tasks.value.findIndex(t => t.id === task.id);
                if (index !== -1) {
                    tasks.value[index] = updatedTask; // Update the task in the list
                }
            });
    }
    idToEdit = 0; // Reset the idToEdit
};

</script>

<template>
    <div class="max-w-4xl mx-auto px-4 py-6">
        <h2 class="text-3xl font-semibold mb-4">Tasks</h2>

        <div class="bg-white shadow-lg rounded-lg p-6 mb-6">
            <h3 class="text-2xl font-semibold mb-4">Add Task</h3>

            <div class="space-y-4">
                <div>
                    <input type="text" v-model="newTaskName" placeholder="Task name"
                        class="w-full p-2 border border-gray-300 rounded-md text-black" />
                </div>

                <div>
                    <select v-model="newTaskAssignee" class="w-full p-2 border border-gray-300 rounded-md text-black">
                        <option v-for="user in users" :key="user.id">{{ user.name }}</option>
                    </select>
                </div>

                <div class="flex gap-4">
                    <select v-model="newTaskPriority" class="w-1/2 p-2 border border-gray-300 rounded-md text-black">
                        <option>High</option>
                        <option>Medium</option>
                        <option>Low</option>
                    </select>

                    <input type="datetime-local" v-model="newTaskDate"
                        class="w-1/2 p-2 border border-gray-300 rounded-md text-black" />
                </div>

                <button @click="addTask"
                    class="w-full py-2 mt-4 bg-blue-600 text-white font-semibold rounded-md hover:bg-blue-700">
                    Add Task
                </button>
            </div>
        </div>

        <div>
            <h3 class="text-2xl font-semibold mb-4">My Tasks</h3>
            <ul class="space-y-4">
                <li v-for="task in tasks.filter(task => !task.completed)" :key="task.id"
                    class="bg-white shadow-md rounded-lg p-4">
                    <div class="flex justify-between items-center">
                        <div class="text-xl font-semibold text-black">{{ task.task_name }}</div>
                        <div :class="{
                            'text-red-600': task.urgency === 'High',
                            'text-orange-600': task.urgency === 'Medium',
                            'text-green-600': task.urgency === 'Low',
                        }" class="font-medium">
                            {{ task.urgency }}
                        </div>
                    </div>

                    <div class="text-gray-600 mt-2">
                        Due: {{ new Date(task.due_date).toLocaleString() }}
                    </div>

                    <button @click="completeTask(task.id)"
                        class="mt-4 py-2 px-4 bg-green-600 text-white font-semibold rounded-md hover:bg-green-700">
                        Complete
                    </button>

                    <!-- Edit Button -->
                    <button @click="editTask(task)"
                        class="mt-4 ml-2 py-2 px-4 bg-yellow-500 font-semibold rounded-md hover:bg-yellow-600 text-black">
                        Edit
                    </button>



                </li>
            </ul>
        </div>

        <!-- Update Task Form -->
        <div v-if="idToEdit" class="mt-6 bg-white p-6 shadow-lg rounded-lg">
            <h3 class="text-2xl font-semibold mb-4">Update Task</h3>
            <input type="text" v-model="newTaskName" placeholder="Updated task name"
                class="w-full p-2 border border-gray-300 rounded-md mb-4 text-black" />
            <div class="flex gap-4 mb-4">
                <select v-model="newTaskPriority" class="w-1/2 p-2 border border-gray-300 rounded-md text-black">
                    <option>High</option>
                    <option>Medium</option>
                    <option>Low</option>
                </select>
                <input type="datetime-local" v-model="newTaskDate"
                    class="w-1/2 p-2 border border-gray-300 rounded-md text-black" />
            </div>
            <button @click="updateTask"
                class="w-full py-2 mt-4 bg-blue-600 text-black font-semibold rounded-md hover:bg-blue-700">
                Update Task
            </button>
        </div>


    </div>
</template>

<style scoped></style>