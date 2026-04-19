# Tracer Web Dashboard

The frontend application for the Tracer distributed tracing platform. Built as a single-page app that connects to the Tracer HTTP query API and visualizes traces, spans, and processes in real time.

## Tech Stack

| Technology | Version | Purpose |
|---|---|---|
| React | 19.2 | UI framework |
| TypeScript | 6.0 | Type-safe development |
| Vite | 8.0 | Build tool and dev server |
| Tailwind CSS | 4.2 | Utility-first styling |
| Motion | 12.38 | Animation library |
| React Router | 7.14 | Client-side routing |

## Development Setup

**Prerequisites:** Node.js (LTS), npm.

```bash
# Install dependencies
npm install

# Start dev server with HMR on http://localhost:5173
npm run dev
```

The dev server proxies all `/api` requests to the Tracer backend. By default it connects to `http://localhost:8080`. Override this by setting the `VITE_PROXY_URL` environment variable.

### Environment Variables

| Variable | Default | Description |
|---|---|---|
| `VITE_API_URL` | `http://localhost:8080` | Public API URL for production builds |
| `VITE_PROXY_URL` | `http://localhost:8080` | Backend URL for dev server proxy |

## Scripts

| Command | Description |
|---|---|
| `npm run dev` | Start Vite dev server with HMR |
| `npm run build` | Type-check with `tsc` then build for production |
| `npm run lint` | Run ESLint across the project |
| `npm run preview` | Preview the production build locally |

## Docker

The web dashboard is included in the root `docker-compose.yml`. To start it alongside the backend:

```bash
# From the project root
docker compose up web
```

This builds the Dockerfile in this directory and exposes the dashboard on port 5173.

## Project Structure

```
web/
├── public/             Static assets
├── src/                Application source code
├── eslint.config.js    ESLint flat config
├── tsconfig.json       Base TypeScript config
├── tsconfig.app.json   App TypeScript config
├── tsconfig.node.json  Node/tooling TypeScript config
└── vite.config.ts      Vite configuration with React + Tailwind plugins
```
