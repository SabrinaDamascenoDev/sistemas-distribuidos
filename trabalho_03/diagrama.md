
# Diagrama

```mermaid
flowchart LR
    A["Produtor<br/>(Client)"] -- "1. envia comando" --> B[("Intermediário<br/>(Broker + fila SQLite)")]
    B -- "2. entrega" --> C["Consumidor<br/>(Worker)"]
    C -. "3. ack: pode apagar" .-> B
    C -- "salva estado" --> D[/"JSON"/]
```