// The project's configuration, read by the mygo CLI. It is plain TypeScript:
// the CLI runs this file with Bun and takes its default export, so the
// defineConfig helper is local rather than a package dependency.
const defineConfig = <T,>(config: T): T => config;

export default defineConfig({
  name: "Hello, React",
  identifier: "com.example.helloreact",
  version: "0.1.0",
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
});
