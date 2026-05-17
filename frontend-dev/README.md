# Frontend Dev — Book Management UI

React + Vite frontend for the Huma book API (Phase 3).

## Prerequisites

- Node.js 18+
- Backend running on port `3000` with `ENV=local`

## Quick start

**Terminal 1 — API**

```bash
cd ..
ENV=local go run .
```

**Terminal 2 — Frontend**

```bash
cd frontend-dev
cp .env.example .env
npm install
npm run dev
```

Open **http://localhost:5173**

## Environment

| Variable | Default | Description |
|----------|---------|-------------|
| `VITE_API_URL` | `http://localhost:3000` | Huma API base URL |

Copy `.env.example` to `.env` to override.

## Project structure

```
frontend-dev/
├── src/
│   ├── api/booksApi.ts    # all HTTP calls to backend
│   ├── config/env.ts      # VITE_* env values
│   ├── types/book.ts      # TypeScript types
│   ├── utils/formatDate.ts
│   ├── components/
│   │   ├── BookForm.tsx   # add / edit form
│   │   ├── BookList.tsx   # list wrapper
│   │   └── BookItem.tsx   # single book card
│   ├── App.tsx            # main page + state
│   └── main.tsx
└── README.md
```

## Features (CRUD)

| Action | UI | API |
|--------|-----|-----|
| Create | Add book form | `POST /books` |
| Read | Library list | `GET /books` |
| Update | Edit → form prefill | `PUT /books/{id}` |
| Delete | Delete + confirm | `DELETE /books/{id}` |

## Notes

- Data is **in-memory** on the backend — restarting the API clears all books.
- CORS is enabled on the API for `http://localhost:5173`.
- API docs (when `ENV=local`): http://localhost:3000/docs

## Build for production

```bash
npm run build
npm run preview
```

Set `VITE_API_URL` to your deployed API URL before building.
