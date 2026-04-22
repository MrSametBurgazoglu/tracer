# WEB — React Dashboard

## OVERVIEW
Single-page React 19 app for trace/span visualization. TanStack React Query for server state, Tailwind 4 for styling, Motion for animations. No UI component library.

## STRUCTURE
```
web/src/
├── api/          # Fetch wrapper: generic request<T>() + 4 typed functions
├── components/   # Layout (sidebar shell), TypeBadge, SpanDetail (slide-in panel), ErrorBoundary
├── hooks/        # useTraces, useSpans, useTraceDetail, useProcesses (React Query wrappers)
├── pages/        # TraceList, TraceDetail (waterfall timeline), SpanList
├── providers/    # QueryProvider (TanStack Query: 30s staleTime, 2 retries)
├── types/        # Domain types: Span, Trace, Process, ApiResponse<T> (snake_case fields)
├── utils/        # format.ts (duration, time, relative time, JSON formatting)
├── test/         # MSW mock server + Vitest setup (jest-dom matchers)
├── App.tsx       # Routes: / (TraceList), /trace/:traceId (TraceDetail), /spans (SpanList)
├── main.tsx      # Entry: StrictMode > QueryProvider > App
└── index.css     # Tailwind 4 @theme (custom dark design system)
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Add API endpoint | `src/api/client.ts` | Add typed function + domain type in `types/index.ts` |
| Add data hook | `src/hooks/useXxx.ts` | Wrap `useQuery` with typed params |
| Add page | `src/pages/XxxPage.tsx` | Default export, add Route in `App.tsx` |
| Add component | `src/components/Xxx.tsx` | Default export, Tailwind utilities only |
| Add nav entry | `src/components/Layout.tsx` | Sidebar nav links with Motion `layoutId` animation |
| Modify theme | `src/index.css` | Tailwind 4 `@theme` block (6 surface levels, cyan accent) |
| Mock API in tests | `src/test/mock-server.ts` | MSW handlers for all 4 endpoints |
| Add test | `*.test.tsx` colocated | Use MSW server, wrap hooks with QueryClientProvider |

## KEY PATTERNS
- **No global client state**: React Query (server) + local useState (UI) only. No Redux/Zustand
- **Manual pagination accumulation**: TraceList/SpanList append pages to local arrays instead of `useInfiniteQuery`
- **Go-style API envelope**: `ApiResponse<T>` with uppercase `Data`/`ErrorMsg` fields — no camelCase transform
- **Tailwind 4 @theme**: Entire design system in CSS (no tailwind.config.js). Custom tokens: `bg-abyss`, `bg-deep`, `text-text-primary`, `bg-accent`
- **Inline SVG icons**: No icon library — all icons are inline SVG defined in-page
- **Dark theme only**: 6 surface levels (void→elevated), electric cyan accent (#00d4ff), noise texture overlay
- **ErrorBoundary**: Only class component (React requirement for error boundaries)
- **Motion animations**: `layoutId` for nav active state, `AnimatePresence` for list/panel transitions

## CONVENTIONS
- **TypeScript strict**: `noUnusedLocals`, `noUnusedParameters`, `erasableSyntaxOnly`, `verbatimModuleSyntax`
- **snake_case API fields** matching Go JSON output (no camelCase transformation)
- **`import type` required** for type-only imports (verbatimModuleSyntax)
- **No enums/namespaces** (erasableSyntaxOnly — TS 6 feature)
- **Default exports** for components, **named exports** for hooks/utilities
- **Colocated tests**: `*.test.tsx` next to source files
- **Vitest globals**: `describe`/`it`/`expect` available without import

## TESTING
- **Vitest** (jsdom) + **Testing Library** + **MSW** (node-based API mocking)
- **Istanbul coverage** (configured, no thresholds)
- Hook test pattern: `createWrapper()` provides `QueryClientProvider` with `retry: false`
- MSW lifecycle: `beforeAll(server.listen)` / `afterEach(resetHandlers)` / `afterAll(close)`

## COMMANDS
```bash
npm run dev          # Vite dev server (localhost:5173, proxies /api → localhost:8080)
npm run build        # tsc -b && vite build
npm run lint         # ESLint flat config
npm test             # vitest run
npm run test:watch   # vitest watch
npm run test:coverage # vitest run --coverage
```
