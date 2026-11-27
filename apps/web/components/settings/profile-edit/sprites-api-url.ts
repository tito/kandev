export const SPRITES_API_URL_KEY = "sprites_api_url";
export const SPRITES_DEFAULT_API_URL = "https://api.sprites.dev";

export function isValidSpritesApiUrl(raw: string): boolean {
  const value = raw.trim();
  if (!value) return true;
  try {
    const url = new URL(value);
    return (url.protocol === "http:" || url.protocol === "https:") && url.host !== "";
  } catch {
    return false;
  }
}

export function parseSpritesApiUrl(config?: Record<string, string>): string {
  return config?.[SPRITES_API_URL_KEY] ?? "";
}
