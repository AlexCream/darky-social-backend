# darky-social-backend

REST API in Go for **Darky**, a blogging social network: accounts, profiles, posts and drafts, a personalized feed, followers, reactions, bookmarks, notifications and content moderation.

> **Team project.** Darky was started by [FoxowDV](https://github.com/FoxowDV), who owns the original repositories. This is a copy published with his permission to showcase my contribution. The full commit history is preserved, so every commit keeps its original author.

## My contribution
I am the main contributor to the backend (71 of the original 133 commits). My work focused on HTTP handlers and data access, including:
- Blogs and drafts: create, edit, publish and delete, ordering and draft handling
- Personalized feed: by tag, by followed users, and reactions per post
- Followers and followed users, user search, and other users' profiles
- Bookmarks, profile settings and error handling across the API
- Keeping the post score in sync in MongoDB

## Features
- About 57 endpoints under `/api`: auth, profile, users, follow, blogs, feed, reactions, bookmarks, reports, admin moderation and notifications
- Session-based authentication (scs with MySQL store) and JWT helpers
- Relational data in **MySQL** (users, followers, notifications, reports) through stored procedures, and post content in **MongoDB**
- Middleware chain with httprouter and alice: CORS, API key check, authentication
- Docker images for development and production

## Tech stack
Go · httprouter · alice · scs · MySQL · MongoDB · JWT · Docker

## Project structure
```
cmd/server/        HTTP server: routes, handlers, middleware, helpers
internal/data/     MySQL access
internal/mongo/    MongoDB access
internal/models/   domain models
test/              request examples
```

## Running locally
Configuration is read from a `.env` file (`DB_DSN`, `MONGODB_URI`). The values in the Dockerfiles are placeholders.

```bash
docker build -t darky-backend .
docker run --name darky-backend -p 50604:3000 -v ./:/app darky-backend
# inside the container
go build ./cmd/server && ./server
```

The database scripts and the docker-compose setup for the whole system are in [darky-social-infra](https://github.com/AlexCream/darky-social-infra).

## Team
- [FoxowDV](https://github.com/FoxowDV): original author
- [AlexCream](https://github.com/AlexCream): backend developer
- Other contributors listed in the commit history
