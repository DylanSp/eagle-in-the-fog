import { once } from "node:events";
import { createServer as createHTTPServer, type Server } from "node:http";
import { fileURLToPath } from "node:url";
import { createServer as createViteServer } from "vite";
import { expect, it } from "vitest";
import { developmentServer } from "./vite.config";

async function listen(server: Server) {
  const ready = once(server, "listening");
  server.listen(0, "127.0.0.1");
  await ready;
  const address = server.address();
  if (!address || typeof address === "string") throw new Error("Expected TCP listener");
  return `http://127.0.0.1:${address.port}`;
}

function close(server: Server) {
  return new Promise<void>((resolve, reject) => {
    server.close((error) => error ? reject(error) : resolve());
  });
}

it("proxies API paths and queries only to the explicit loopback service", async () => {
  const proxied: string[] = [];
  const backend = createHTTPServer((request, response) => {
    proxied.push(request.url ?? "");
    response.end("Test backend");
  });
  const target = await listen(backend);
  try {
    const vite = await createViteServer({
      configFile: false,
      root: fileURLToPath(new URL(".", import.meta.url)),
      server: { ...developmentServer(undefined, target), middlewareMode: true, ws: false },
    });
    try {
      const frontend = createHTTPServer(vite.middlewares);
      const origin = await listen(frontend);
      try {
        const api = await fetch(`${origin}/api/v1/test?value=a%2Fb&value=c`);
        expect(await api.text()).toBe("Test backend");
        const index = await fetch(origin);
        expect(await index.text()).toContain("<title>Eagle in the Fog</title>");
        for (const path of ["/api", "/apiary", "/elsewhere/api/v1/test"]) {
          const response = await fetch(origin + path);
          expect(await response.text()).not.toBe("Test backend");
        }
        expect(proxied).toEqual(["/api/v1/test?value=a%2Fb&value=c"]);
      } finally {
        await close(frontend);
      }
    } finally {
      await vite.close();
    }
  } finally {
    await close(backend);
  }
});

it("rejects invalid ports and nonlocal or credential-bearing targets", () => {
  const target = "http://127.0.0.1:8080";
  expect(developmentServer("5180", target)).toMatchObject({
    host: "127.0.0.1", port: 5180, strictPort: true,
  });
  for (const port of ["", "0", "65536", "-1", "1.0"]) {
    expect(() => developmentServer(port, target)).toThrow("EAGLE_DEV_PORT");
  }
  for (const invalid of [undefined, "http://example.test:8080", "http://127.0.0.1:0",
    "http://127.0.0.1:65536", target + "/api", target + "?token=secret",
    "http://name:secret@127.0.0.1:8080"]) {
    expect(() => developmentServer(undefined, invalid)).toThrow(/^EAGLE_DEV_GHQ_TARGET/);
  }
});
