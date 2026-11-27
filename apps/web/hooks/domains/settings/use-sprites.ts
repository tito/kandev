"use client";

import { useEffect } from "react";
import {
  getSpritesStatus,
  listSpritesInstances,
  type SpritesTarget,
} from "@/lib/api/domains/sprites-api";
import { useAppStore } from "@/components/state-provider";

export type { SpritesTarget };

export function useSprites({ secretId, apiUrl = "" }: SpritesTarget) {
  const status = useAppStore((state) => state.sprites.status);
  const instances = useAppStore((state) => state.sprites.instances);
  const loaded = useAppStore((state) => state.sprites.loaded);
  const loading = useAppStore((state) => state.sprites.loading);
  const loadedKey = useAppStore((state) => state.sprites.key);
  const setSpritesStatus = useAppStore((state) => state.setSpritesStatus);
  const setSpritesInstances = useAppStore((state) => state.setSpritesInstances);
  const setSpritesLoading = useAppStore((state) => state.setSpritesLoading);
  const key = JSON.stringify([secretId ?? "", apiUrl.trim()]);

  useEffect(() => {
    if (!secretId || loading || (loaded && loadedKey === key)) return;
    setSpritesLoading(true, key);
    const target = { secretId, apiUrl };

    Promise.all([
      getSpritesStatus(target, { cache: "no-store" }),
      listSpritesInstances(target, { cache: "no-store" }),
    ])
      .then(([statusRes, instancesRes]) => {
        setSpritesStatus(statusRes);
        setSpritesInstances(instancesRes ?? []);
      })
      .catch(() => {
        setSpritesStatus({ connected: false, token_configured: false, instance_count: 0 });
        setSpritesInstances([]);
      })
      .finally(() => {
        setSpritesLoading(false);
      });
  }, [
    apiUrl,
    key,
    loaded,
    loadedKey,
    loading,
    secretId,
    setSpritesStatus,
    setSpritesInstances,
    setSpritesLoading,
  ]);

  return { status, instances, loaded, loading };
}
