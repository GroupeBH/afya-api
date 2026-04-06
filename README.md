# Afya API

Production-ready REST API for a healthcare application built with Go, Gin, MongoDB, Redis, JWT authentication, and clean architecture principles.

## Stack

- Go
- Gin
- MongoDB official driver
- Redis
- JWT auth with refresh sessions
- Zap logging
- Docker + docker-compose

## Project Structure

```text
.
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── run.go
├── config/
├── internal/
│   ├── auth/
│   ├── chat/
│   ├── doctors/
│   ├── medical/
│   ├── patients/
│   ├── prescriptions/
│   └── users/
├── middleware/
├── pkg/
├── .env.example
├── docker-compose.yml
├── Dockerfile
└── main.go
```

## Features

- Register and login with phone/password
- JWT access token and refresh token rotation
- Redis-backed access-token blacklist and refresh-session storage
- Role-based access for `PATIENT` and `DOCTOR`
- Patient and doctor profiles
- Doctor-patient linking
- Medical consultations and patient records
- Prescriptions with medication reminders
- Patient-doctor chat
- Firebase Cloud Messaging (FCM) device registration for push notifications
- Redis rate limiting and patient profile caching
- Pagination for list endpoints

## Configuration

The project now uses separate environment files depending on how you run it:

- `.env.example`: run the API directly on your machine with local services on `localhost`
- `.env.docker`: local Docker environment used by `docker compose up`
- `.env.docker.example`: template for the Docker local environment
- `.env.production.example`: production template for MongoDB Atlas + Upstash Redis

### Redis configuration modes

For local Redis, use:

```env
REDIS_URL=
REDIS_ADDR=localhost:6379
REDIS_USERNAME=
REDIS_PASSWORD=
REDIS_DB=0
REDIS_TLS_ENABLED=false
```

For Upstash in production, prefer the full URL:

```env
REDIS_URL=rediss://default:<password>@<upstash-host>:6379
REDIS_TLS_ENABLED=true
```

When `REDIS_URL` is set, it takes priority over `REDIS_ADDR`.

To enable Firebase Cloud Messaging, set:

```env
FCM_ENABLED=true
FCM_PROJECT_ID=your-firebase-project-id
FCM_CREDENTIALS_FILE=/absolute/path/to/firebase-service-account.json
```

## Running Locally

```bash
docker compose up --build
```

This starts:

- the API on `http://localhost:8080`
- MongoDB on `localhost:27017`
- Redis on `localhost:6379`

The API container reads its variables from `.env.docker`, which is already configured for the local Docker network:

```env
MONGODB_URI=mongodb://mongo:27017
REDIS_ADDR=redis:6379
```

Or run dependencies separately and start the API:

```bash
go run .
```

For a non-Docker local run, start MongoDB and Redis on your machine and copy `.env.example` to `.env`.

## Production with Atlas and Upstash

MongoDB and Redis are not intended to run as production containers in this project.

- MongoDB production should use MongoDB Atlas via `MONGODB_URI`
- Redis production should use Upstash via `REDIS_URL`

Example flow:

```bash
docker compose -f docker-compose.prod.yml up --build -d
```

Before running that command, edit `.env.production` and replace every placeholder with your real MongoDB Atlas, Upstash and JWT values.

`docker-compose.prod.yml` only starts the API container, so MongoDB Atlas and Upstash stay fully external.

## Key Routes

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/users/me`
- `POST /api/v1/patients/profile`
- `GET /api/v1/patients/me`
- `GET /api/v1/patients/:patientId`
- `POST /api/v1/patients/:patientId/link-doctor`
- `POST /api/v1/doctors/profile`
- `GET /api/v1/doctors/me`
- `GET /api/v1/doctors/patients`
- `POST /api/v1/medical/consultations`
- `GET /api/v1/medical/patients/:patientId/records`
- `POST /api/v1/prescriptions`
- `POST /api/v1/prescriptions/:prescriptionId/reminders`
- `GET /api/v1/prescriptions/patients/:patientId`
- `POST /api/v1/chat/messages`
- `GET /api/v1/chat/conversations/:otherUserId`
- `POST /api/v1/notifications/devices`
- `POST /api/v1/notifications/devices/unregister`

## Example Requests

Register a patient:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+243900000001",
    "password": "StrongPass123!",
    "role": "PATIENT"
  }'
```

Register a doctor:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+243900000002",
    "password": "StrongPass123!",
    "role": "DOCTOR"
  }'
```

Create a patient profile:

```bash
curl -X POST http://localhost:8080/api/v1/patients/profile \
  -H "Authorization: Bearer <PATIENT_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Amina",
    "last_name": "Kasongo",
    "date_of_birth": "1994-03-22",
    "gender": "female",
    "blood_type": "O+",
    "allergies": ["penicillin"],
    "chronic_conditions": ["asthma"],
    "emergency_contact": {
      "name": "Jean Kasongo",
      "phone": "+243900000099",
      "relationship": "Brother"
    }
  }'
```

Create a doctor profile:

```bash
curl -X POST http://localhost:8080/api/v1/doctors/profile \
  -H "Authorization: Bearer <DOCTOR_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "David",
    "last_name": "Ilunga",
    "specialty": "Cardiology",
    "license_number": "DRC-MED-2048",
    "hospital": "Afya General Hospital",
    "years_of_experience": 12
  }'
```

Link a patient to the authenticated doctor:

```bash
curl -X POST http://localhost:8080/api/v1/patients/<PATIENT_ID>/link-doctor \
  -H "Authorization: Bearer <DOCTOR_ACCESS_TOKEN>"
```

Add a consultation:

```bash
curl -X POST http://localhost:8080/api/v1/medical/consultations \
  -H "Authorization: Bearer <DOCTOR_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "patient_id": "<PATIENT_ID>",
    "consultation_date": "2026-03-31T09:30:00Z",
    "symptoms": ["headache", "fatigue"],
    "diagnosis": "Mild dehydration",
    "notes": "Increase fluid intake and monitor temperature.",
    "vital_signs": {
      "temperature": "37.1C",
      "blood_pressure": "118/76"
    },
    "follow_up_date": "2026-04-07"
  }'
```

Create a prescription with reminders:

```bash
curl -X POST http://localhost:8080/api/v1/prescriptions \
  -H "Authorization: Bearer <DOCTOR_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "patient_id": "<PATIENT_ID>",
    "notes": "Take after meals.",
    "starts_at": "2026-03-31T08:00:00Z",
    "ends_at": "2026-04-07T08:00:00Z",
    "medications": [
      {
        "name": "Paracetamol",
        "dosage": "500mg",
        "frequency": "Twice daily",
        "duration_days": 7,
        "instructions": "Take after breakfast and dinner"
      }
    ],
    "reminders": [
      {
        "medication_name": "Paracetamol",
        "remind_at": "2026-03-31T09:00:00Z",
        "message": "Morning dose"
      }
    ]
  }'
```

Send a chat message:

```bash
curl -X POST http://localhost:8080/api/v1/chat/messages \
  -H "Authorization: Bearer <PATIENT_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "recipient_id": "<DOCTOR_USER_ID>",
    "content": "Good morning doctor, I have a follow-up question."
  }'
```

Register an FCM device token:

```bash
curl -X POST http://localhost:8080/api/v1/notifications/devices \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "device_token": "<FCM_DEVICE_TOKEN>",
    "platform": "android",
    "device_id": "pixel-8-pro",
    "app_version": "1.0.0"
  }'
```
