# ⚙️ Flow & Pseudo-code

## Flowchart

```mermaid
flowchart TD
    A[POST /enrollment/join] --> B[Check if Player exists]
    B -->|Not Found| X[Return 404 Player Not Found]
    B --> C[Check if Event exists and is Active]
    C -->|Not Found| Y[Return 404 Event Not Found]
    C --> D[Check Enrollment Exists]
    D -->|Yes| Z[Return Existing Enrollment DTO]
    D -->|No| E[Begin Transaction]
    E --> F[Find Group with SELECT FOR UPDATE]
    F -->|Group Found| G[Assign Player]
    F -->|No Group Found| H[Create New Group]
    G --> I[Insert Enrollment + Increment Group Capacity]
    H --> I
    I --> J[Commit Transaction]
    J --> K[Return Enrollment DTO]
```

## Pseudo-code

```go
func JoinEvent(playerId, eventId int32) (EnrollmentDto, error) {
    // 1. player kontrol
    player := playerRepo.GetById(playerId)
    if player == nil { return nil, PlayerNotFound }

    // 2. event kontrol
    event := eventRepo.GetById(eventId)
    if event == nil || event.Status != Active {
        return nil, EventNotFound
    }

    // 3. idempotency check
    if enrollRepo.Exists(eventId, playerId) {
        return enrollRepo.GetEnrollmentDto(eventId, playerId)
    }

    // 4. transaction
    return tx(func() {
        group := groupRepo.FindAvailableForUpdate(eventId, category)
        if group == nil { group = groupRepo.Create(eventId, category) }
        enrollment := enrollRepo.Create(eventId, group.Id, playerId)
        groupRepo.IncrementCapacity(group.Id)
        return enrollment
    })
}
```

