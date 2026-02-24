# TodoList API (Golang + PostgreSQL + Docker)

A simple TodoList service built with **Golang** and **PostgreSQL**, running in **Docker**, with logs printed to stdout.

---

## Project Structure

```text
todolist-go/
├─ main.go
├─ models.go
├─ handlers.go
├─ database.go
├─ go.mod
├─ Dockerfile
├─ docker-compose.yml
```

---

## Requirements

* Docker & Docker Compose
* Go 1.21+

---

## Run

```bash
docker compose up --build
```

* API runs on port **8008**
* PostgreSQL runs on port **5432**

> The API waits for PostgreSQL to be ready before connecting.

---

## Endpoints

| Method | Endpoint                 | Body / Query                                         | Description                 |
| ------ | ------------------------ | ---------------------------------------------------- | --------------------------- |
| POST   | `/users`                 | `{"name":"Yurii"}`                                   | Create a new user           |
| POST   | `/todos`                 | `{"user_name":"Yurii","title":"Todo","done":false}`  | Create a todo for a user    |
| PUT    | `/todos`                 | `{"id":"<TODO_UUID>","title":"Updated","done":true}` | Update a todo by UUID       |
| DELETE | `/todos/<TODO_UUID>`     | —                                                    | Delete a todo by UUID       |
| GET    | `/todos?user_name=Yurii` | —                                                    | Get all todos of a user     |
| GET    | `/todo?id=<TODO_UUID>`   | —                                                    | Get a specific todo by UUID |

---

## Example curl Commands

```bash
# Create a user
curl -X POST http://localhost:8008/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Yurii"}'

# Create a todo
curl -X POST http://localhost:8008/todos \
  -H "Content-Type: application/json" \
  -d '{"user_name":"Yurii","title":"My first todo","done":false}'

# Update a todo
curl -X PUT http://localhost:8008/todos \
  -H "Content-Type: application/json" \
  -d '{"id":"<TODO_UUID>","title":"Updated Todo","done":true}'

# Delete a todo
curl -X DELETE http://localhost:8008/todos/<TODO_UUID>

# Get todos for a user
curl -X GET "http://localhost:8008/todos?user_name=Yurii"

# Get a specific todo
curl -X GET "http://localhost:8008/todo?id=<TODO_UUID>"
```

---

## Notes

* User UUID is generated automatically.
* Todos can now be created by specifying `user_name`; the server finds the UUID automatically.
* Logs are printed in **stdout** (accessible via `docker compose logs api`).
* Tables `users` and `todos` are created automatically at startup.
 
