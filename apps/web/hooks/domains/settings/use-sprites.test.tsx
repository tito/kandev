import { renderHook, waitFor } from "@testing-library/react";
import type { PropsWithChildren } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { StateProvider } from "@/components/state-provider";
import { getSpritesStatus, listSpritesInstances } from "@/lib/api/domains/sprites-api";
import { useSprites, type SpritesTarget } from "./use-sprites";

vi.mock("@/lib/api/domains/sprites-api", () => ({
  getSpritesStatus: vi.fn(async () => ({
    connected: true,
    token_configured: true,
    instance_count: 0,
  })),
  listSpritesInstances: vi.fn(async () => []),
}));

function Wrapper({ children }: PropsWithChildren) {
  return <StateProvider>{children}</StateProvider>;
}

describe("useSprites", () => {
  beforeEach(() => vi.clearAllMocks());

  it("loads again when the API URL changes", async () => {
    const { result, rerender } = renderHook((target: SpritesTarget) => useSprites(target), {
      wrapper: Wrapper,
      initialProps: { secretId: "s1", apiUrl: "" },
    });
    await waitFor(() => expect(result.current.loaded).toBe(true));
    expect(getSpritesStatus).toHaveBeenCalledTimes(1);

    rerender({ secretId: "s1", apiUrl: "https://replica" });
    await waitFor(() => expect(getSpritesStatus).toHaveBeenCalledTimes(2));
    expect(getSpritesStatus).toHaveBeenLastCalledWith(
      { secretId: "s1", apiUrl: "https://replica" },
      { cache: "no-store" },
    );
    expect(listSpritesInstances).toHaveBeenCalledTimes(2);
  });

  it("does not load again for the same target", async () => {
    const { result, rerender } = renderHook((target: SpritesTarget) => useSprites(target), {
      wrapper: Wrapper,
      initialProps: { secretId: "s1", apiUrl: "" },
    });
    await waitFor(() => expect(result.current.loaded).toBe(true));
    rerender({ secretId: "s1", apiUrl: "" });
    await new Promise((r) => setTimeout(r, 20));
    expect(getSpritesStatus).toHaveBeenCalledTimes(1);
  });
});
