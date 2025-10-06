# 🗂️ ERD (Entity Relationship Diagram)

```mermaid
erDiagram
    Player ||--o{ Enrollment : enrolls
    Event  ||--o{ Group      : has
    Event  ||--o{ Enrollment : includes
    Group  ||--o{ Enrollment : contains

    Player {
        int32 Id PK
        string Username
        string Email
        int8   Level
        datetime CreatedAt
        datetime UpdatedAt
        datetime DeletedAt
    }

    Event {
        int32 Id PK
        string Name
        int8   Status
        datetime CreatedAt
        datetime UpdatedAt
        datetime DeletedAt
    }

    Group {
        int32 Id PK
        int32 EventId FK
        int8   Category
        int8   Capacity
        datetime CreatedAt
        datetime UpdatedAt
        datetime DeletedAt
    }

    Enrollment {
        int32 Id PK
        int32 PlayerId FK
        int32 EventId FK
        int32 GroupId FK
        datetime CreatedAt
    }
```