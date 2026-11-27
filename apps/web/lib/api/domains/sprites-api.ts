import { fetchJson, type ApiRequestOptions } from "../client";
import type { SpritesStatus, SpritesInstance, SpritesTestResult } from "@/lib/types/http-sprites";

export type SpritesTarget = { secretId?: string; apiUrl?: string };

function withTarget(path: string, target: SpritesTarget): string {
  const params = new URLSearchParams();
  if (target.secretId) params.set("secret_id", target.secretId);
  const apiUrl = target.apiUrl?.trim();
  if (apiUrl) params.set("api_url", apiUrl);
  const query = params.toString();
  return query ? `${path}?${query}` : path;
}

export async function getSpritesStatus(
  target: SpritesTarget,
  options?: ApiRequestOptions,
): Promise<SpritesStatus> {
  return fetchJson<SpritesStatus>(withTarget("/api/v1/sprites/status", target), options);
}

export async function listSpritesInstances(
  target: SpritesTarget,
  options?: ApiRequestOptions,
): Promise<SpritesInstance[]> {
  return fetchJson<SpritesInstance[]>(withTarget("/api/v1/sprites/instances", target), options);
}

export async function destroySprite(
  name: string,
  target: SpritesTarget,
  options?: ApiRequestOptions,
): Promise<void> {
  return fetchJson<void>(
    withTarget(`/api/v1/sprites/instances/${encodeURIComponent(name)}`, target),
    {
      ...options,
      init: { method: "DELETE", ...(options?.init ?? {}) },
    },
  );
}

export async function destroyAllSprites(
  target: SpritesTarget,
  options?: ApiRequestOptions,
): Promise<{ success: boolean; destroyed: number }> {
  return fetchJson<{ success: boolean; destroyed: number }>(
    withTarget("/api/v1/sprites/instances", target),
    {
      ...options,
      init: { method: "DELETE", ...(options?.init ?? {}) },
    },
  );
}

export async function testSpritesConnection(
  target: SpritesTarget,
  options?: ApiRequestOptions,
): Promise<SpritesTestResult> {
  return fetchJson<SpritesTestResult>(withTarget("/api/v1/sprites/test", target), {
    ...options,
    init: { method: "POST", ...(options?.init ?? {}) },
  });
}
