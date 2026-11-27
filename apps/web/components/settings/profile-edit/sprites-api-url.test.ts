import { describe, expect, it } from "vitest";
import { isValidSpritesApiUrl, parseSpritesApiUrl } from "./sprites-api-url";

describe("isValidSpritesApiUrl", () => {
  it.each(["", "  ", "https://h", "http://127.0.0.1:8080", " https://api.x/v "])(
    "accepts %j",
    (raw) => expect(isValidSpritesApiUrl(raw)).toBe(true),
  );
  it.each(["ftp://x", "x", "not a url", "https://", "/relative"])("rejects %j", (raw) =>
    expect(isValidSpritesApiUrl(raw)).toBe(false),
  );
});

describe("parseSpritesApiUrl", () => {
  it("reads the saved URL and defaults to empty", () => {
    expect(parseSpritesApiUrl({ sprites_api_url: "https://replica" })).toBe("https://replica");
    expect(parseSpritesApiUrl(undefined)).toBe("");
  });
});
