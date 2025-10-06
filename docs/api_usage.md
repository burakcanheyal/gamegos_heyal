# 📘 API Usage

**Base URL:** `http://127.0.0.1:8001`

## Players

### Get All Players
**GET** `/player`  
Response:
```json
[
  {
    "Id": 1,
    "username": "OyuncuBronz1",
    "email": "burakcanheyal@gmail.com",
    "level": 1
  },
  {
    "Id": 2,
    "username": "OyuncuBronz2",
    "email": "burakcanheyal@gmail.com",
    "level": 2
  },
  {
    "Id": 3,
    "username": "OyuncuBronz3",
    "email": "burakcanheyal@gmail.com",
    "level": 3
  },
  {
    "Id": 14,
    "username": "OyuncuSilver1",
    "email": "burakcanheyal@gmail.com",
    "level": 21
  }
]

```

### Get Player by ID
**GET** `/player/{id}`  
Response:
```json
{
  "Id": 2,
  "username": "OyuncuBronz2",
  "email": "burakcanheyal@gmail.com",
  "level": 2
}

```

---

## Events

### Get All Events
**GET** `/event`  
Response:
```json
[
  {
    "Id": 1,
    "name": "Etkinlik1",
    "Status": 1
  }
]

```

### Get Event by ID
**GET** `/event/{id}`  
Response:
```json
{
  "id": 1,
  "name": "Etkinlik1",
  "status": 1
}
```

---

## Groups

### Get All Groups
**GET** `/group`  
Response:
```json
[
  {
    "id": 2,
    "eventId": 1,
    "eventName": "Etkinlik1",
    "category": "Bronze",
    "capacity_left": 0,
    "players": [
      {
        "Id": 1,
        "username": "OyuncuBronz1",
        "email": "burakcanheyal@gmail.com",
        "level": 1
      },
      {
        "Id": 2,
        "username": "OyuncuBronz2",
        "email": "burakcanheyal@gmail.com",
        "level": 2
      }
    ]
  },
  {
    "id": 1,
    "eventId": 1,
    "eventName": "Etkinlik1",
    "category": "Silver",
    "capacity_left": 8,
    "players": [
      {
        "Id": 14,
        "username": "OyuncuSilver1",
        "email": "burakcanheyal@gmail.com",
        "level": 21
      }
    ]
  }
]

```

### Get Group by ID
**GET** `/group/{id}`  
Response:
```json
{
  "id": 1,
  "eventId": 1,
  "eventName": "Etkinlik1",
  "category": "Silver",
  "capacity_left": 8,
  "players": [
    {
      "Id": 14,
      "username": "OyuncuSilver1",
      "email": "burakcanheyal@gmail.com",
      "level": 21
    }
  ]
}

```

---

## Enrollment

### Join Event
**POST** `/enrollment/join`  
Request:
```json
{
  "playerId": 14,
  "eventId": 1
}

```
Response:
```json
{
  "playerName": "OyuncuSilver1",
  "eventName": "Etkinlik1",
  "playerId": 14,
  "eventId": 1,
  "groupId": 1,
  "message": "Etkinliğe yeni kayıt",
  "enrollmentDate": "2025-08-31T01:26:26.560827633Z"
}

```
