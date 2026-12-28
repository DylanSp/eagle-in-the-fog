import { fileURLToPath } from "node:url";
import { defineConfig, type ServerOptions } from "vite";

const frontendDirectory = fileURLToPath(new URL(".", import.meta.url));

export function developmentServer(
  port = "5173",
  target?: string,
): ServerOptions {
  if (!/^[0-9]{1,5}$/.test(port) || Number(port) < 1 || Number(port) > 65535) {
    throw new Error("EAGLE_DEV_PORT must be a port from 1 through 65535.");
  }

  // Use numeric loopback addresses to avoid resolving remote names. Require
  // an explicit port and an origin with no credentials, query or path.
  const origin = target?.match(/^http:\/\/(?:127\.0\.0\.1|\[::1\]):([0-9]{1,5})\/?$/);
  const targetPort = Number(origin?.[1]);
  if (!target || !origin || targetPort < 1 || targetPort > 65535) {
    throw new Error("EAGLE_DEV_GHQ_TARGET must be an HTTP loopback origin with a valid port.");
  }

  return {
    host: "127.0.0.1",
    port: Number(port),
    strictPort: true,
    fs: { allow: [frontendDirectory] },
    proxy: { "^/api/": { target: new URL(target).origin } },
  };
}

export default defineConfig(({ command, mode, isPreview }) => ({
  publicDir: false,
  envDir: false,
  envPrefix: "EAGLE_BROWSER_PUBLIC_",
  server: command === "serve" && mode !== "test" && !isPreview
    ? developmentServer(process.env.EAGLE_DEV_PORT, process.env.EAGLE_DEV_GHQ_TARGET)
    : undefined,
  build: {
    outDir: fileURLToPath(new URL("../internal/ghq/web/dist/", import.meta.url)),
    emptyOutDir: true,
    sourcemap: false,
  },
}));
