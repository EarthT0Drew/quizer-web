# Quizer Live
A web application to create quizzes, then play them live.

> This application is still in very early development. Everything is subject to change.

## Features
⚠️ The architecture is still under development. Everything is subject to change.
- [ ] Backend
    - [ ] SQLite database
        - [ ] Quiz standardization
    - [ ] Quiz creation
    - [ ] Quiz recall
    - [ ] One question at a time
    - [ ] Live
- [ ] API
    - [ ] Creation
    - [ ] Playing
    - [ ] Live
- [ ] Frontend
    - TBD

## Building

### Server
The server backend uses Docker to both compile and package the code.
#### Steps
0. Install Docker and get internet access.
1. Navigate to `/server/`
2. Run the following command. Super user privileges may be needed.
``` Bash
docker build --network host ./
```

The server is now a Docker image. To start it, return to the root directory `/` and run:
``` Bash
docker compose up
```
This runs both the server and a PostgreSQL database alongside each other.