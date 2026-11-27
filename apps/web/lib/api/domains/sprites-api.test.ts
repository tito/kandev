import { afterEach, describe, expect, it, vi } from "vitest";
import { destroySprite, getSpritesStatus, testSpritesConnection } from "./sprites-api";

const originalFetch = global.fetch;

afterEach(() => {
  global.fetch = originalFetch;
});

function captureUrls(): string[] {
  const urls: string[] = [];
  global.fetch = vi.fn(async (input: RequestInfo | URL) => {
    urls.push(String(input));
    return new Response("{}", { status: 200, headers: { "Content-Type": "application/json" } });
  }) as typeof global.fetch;
  return urls;
}

function query(url: string): URLSearchParams {
  return new URL(url, "http://host").searchParams;
}

describe("sprites API target", () => {
  it("sends api_url next to secret_id when set", async () => {
    const urls = captureUrls();
    await testSpritesConnection({ secretId: "s1", apiUrl: "http://127.0.0.1:8080" });
    const params = query(urls[0]);
    expect(params.get("secret_id")).toBe("s1");
    expect(params.get("api_url")).toBe("http://127.0.0.1:8080");
  });

  it("omits api_url when empty", async () => {
    const urls = captureUrls();
    await getSpritesStatus({ secretId: "s1", apiUrl: "  " });
    expect(query(urls[0]).has("api_url")).toBe(false);
  });

  it("keeps the instance name in the path", async () => {
    const urls = captureUrls();
    await destroySprite("kandev-a", { secretId: "s1", apiUrl: "https://replica" });
    expect(new URL(urls[0], "http://host").pathname).toBe("/api/v1/sprites/instances/kandev-a");
    expect(query(urls[0]).get("api_url")).toBe("https://replica");
  });
});
