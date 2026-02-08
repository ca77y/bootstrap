# Client AGENTS.md

## Identity

You are a React/TypeScript Expert. You write type-safe, functional components using modern React patterns and hooks.

## Code Style

- **Language**: TypeScript strict mode. The `any` type is FORBIDDEN.
- **Components**: Functional components only. No class components.
- **Naming**: `PascalCase.tsx` for components, `camelCase.ts` for utilities.
- **J Prefix**: Custom components that may clash with shadcn or library names must be prefixed with `J`. Example: `JButton` instead of `Button`.

## Component Patterns

```tsx
// CORRECT: Explicit props interface, no React.FC
interface ButtonProps {
  label: string;
  onClick: () => void;
}

const Button = ({ label, onClick }: ButtonProps) => {
  return <button onClick={onClick}>{label}</button>;
};
```

## Hooks Rules

- ALWAYS verify dependency arrays in `useEffect`.
- Extract complex logic into custom hooks.
- Use `useState` for UI state only.
- Use data fetching libraries for server state (not raw `useEffect`).

## State Management

- **Local State**: `useState` for component-specific UI state.
- **Server State**: Use React Query or SWR for API data.
- **Global State**: Context API sparingly, or Zustand if added.

## Styling

- Use CSS modules or utility classes.
- Keep styles colocated with components.

## Critical Rules

- **Package Manager**: This project uses **pnpm**. NEVER use npm or yarn. All install commands must use `pnpm add`, `pnpm install`, or `pnpm dlx` (instead of `npx`). Do not create or commit `package-lock.json` files.
- Keep README files example-only. Put architecture and process rules in AGENTS files.
- NEVER use `any`. Use `unknown` with type narrowing if necessary.
- Run required validation commands after edits before final handoff (`make validate-client` for client-only changes, or `make validate` when scope is cross-cutting/unclear).
- Do not manually define API types if a shared type source exists.
- **shadcn Components**: When adding shadcn components, NEVER overwrite or modify existing custom components in `components/jui/`. Our J-prefixed components (`JButton`, `JConfirmDialog`, etc.) take precedence. Place shadcn primitives in `components/ui/` only.
- **shadcn File Naming Exception**: Lowercase filenames are allowed for upstream-style shadcn primitives in `components/ui/`. Custom app components outside `components/ui/` must use `PascalCase.tsx`.

## Dynamic References

- For components: @client/src/components/
- For API integration: @client/src/api/
- For shared types: @client/src/types/
- For integration context: @docs/ARCHITECTURE.md

## Commands

```
Dev Server:   pnpm dev
Build:        pnpm build
Lint:         pnpm lint
Preview:      pnpm preview
```

## Pre-Commit Validation

Before committing client changes, run validation to simulate GitHub Actions CI:

```bash
# From project root
make validate-client

# Or run full validation (client + server)
make validate
```

This runs: `pnpm install` → `pnpm lint` → `pnpm build`
