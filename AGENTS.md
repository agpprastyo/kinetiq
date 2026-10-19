# Project Guidelines & Rules

## Package Manager & JavaScript/TypeScript Runtime Rule
- **ALWAYS use `bun`** for all JavaScript and TypeScript execution, testing, package management, and script running across the workspace (e.g., `bun run <script>`, `bun test`, `bun install`, `bun add <pkg>`, `bunx <cmd>`).
- **NEVER use `npm`, `pnpm`, or `yarn`** directly in shell commands or scripts.
  - For `apps/web`: Use `bun run check`, `bun run build`, `bun test`, `bun dev`.
  - For `apps/auth`: Use `bun test`, `bunx tsc --noEmit`, `bun run src/index.ts`.
  - For `packages/sdk`: Use `bun test`, `bun run build`.
