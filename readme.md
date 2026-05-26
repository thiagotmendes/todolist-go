# Todolist

API REST simples de lista de tarefas desenvolvido para estudos sobre a linguagem de programação, escrita em Go puro com banco de dados SQLite.

## Tecnologias

- **Go** — linguagem principal
- **SQLite** (`modernc.org/sqlite`) — banco de dados embutido, sem dependência externa
- **`net/http`** — servidor HTTP da biblioteca padrão, sem frameworks

## Estrutura

```
todolist/
├── cmd/
│   ├── main.go       # ponto de entrada, roteamento e inicialização do servidor
│   └── handlers.go   # handlers HTTP e middleware de CORS
├── db/
│   ├── db.go         # conexão com o banco de dados
│   ├── migrations.go # criação das tabelas
│   └── todo.go       # operações CRUD no banco
├── go.mod
├── go.sum
└── todolist.db       # arquivo do banco de dados SQLite (gerado automaticamente)
```

## Endpoints

| Método | Rota          | Descrição                          |
|--------|---------------|------------------------------------|
| GET    | `/todos`      | Lista todas as tarefas             |
| POST   | `/todos`      | Cria uma nova tarefa               |
| PUT    | `/todos/{id}` | Marca uma tarefa como concluída    |

### Exemplos

**Criar tarefa**
```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Estudar Go"}'
```

**Listar tarefas**
```bash
curl http://localhost:8080/todos
```

**Marcar como concluída**
```bash
curl -X PUT http://localhost:8080/todos/1
```

## Como executar

```bash
go run ./cmd
```

O servidor sobe em `http://localhost:8080`. O banco de dados `todolist.db` é criado automaticamente na primeira execução.
