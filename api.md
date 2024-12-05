# GET /api/users/
```
[
    {
        "id": int,
        "name": str
    },
    ...
]
```

# GET /api/tasks/
```
[
    {
        "id": int,
        "task_name": str,
        "urgency": str,
        "assignedTo": int,
        "due_date": str
    },
    ...
]
```

# POST /api/task/
Send an object to be added
```
{
    "id": int,
    "task_name": str,
    "urgency": str,
    "assignedTo": int,
    "due_date": str
}
```

# PUT /api/task/
Send an object to be updated
```
{
    "id": int,
    "task_name": str,
    "urgency": str,
    "assignedTo": int,
    "due_date": str
}
```


# DELETE /api/task/
Deletes task with the same ID as the object you sent
```
{
    "id": int,
    "task_name": str,
    "urgency": str,
    "assignedTo": int,
    "due_date": str
}
```

# GET /api/messages/
```
[
    {
        id: int,
        sender: int,
        message: str,
        timestamp: str
    },
    ...
]
```

# POST /api/message/
Send an object to be added
```
{
    id: int,
    sender: int,
    message: str,
    timestamp: str
}
```

# DELETE /api/message/
Deletes a message with the same ID
```
{
    id: int,
    sender: int,
    message: str,
    timestamp: str
}
```