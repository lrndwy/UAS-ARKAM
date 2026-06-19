# Infrastructure Monitoring Dashboard

Production-ready UAS demo — 4-server architecture: Nginx LB + **Security Stack** (ModSecurity, Fail2ban, Suricata) on Server 1, Apache + Go backend, MySQL, and Redis.

## Stack

- **Frontend:** React, TypeScript, Vite, TailwindCSS, Shadcn UI, TanStack Query, Recharts
- **Backend:** Go, Gin, GORM, Redis caching
- **Database:** MySQL (external)
- **Cache:** Redis (external)

## Quick Start

See [docs/INSTALLATION.md](docs/INSTALLATION.md) for local development setup.

## Documentation

- [API Reference](docs/API.md)
- [Installation Guide](docs/INSTALLATION.md)
- [Deployment Guide](docs/DEPLOYMENT.md)

## Project Structure

```
backend/          Go API (clean architecture)
frontend/         React SPA
deploy/           4-server deployment configs (Nginx, Apache, env)
docs/             Documentation
docker-compose.dev.yml
```

## License

Academic demo project — UAS ARKAM.
