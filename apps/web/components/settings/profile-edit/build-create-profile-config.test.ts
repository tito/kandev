import { describe, expect, it } from "vitest";
import { buildProfileConfig, type BuildProfileConfigInput } from "./build-create-profile-config";

const base: BuildProfileConfigInput = {
  isRemote: true,
  isSprites: true,
  isDocker: false,
  isLocalDocker: false,
  spritesApiUrl: "",
  networkPolicyRules: [],
  remoteCredentials: [],
  configBundleIds: [],
  agentEnvVars: {},
  gitIdentityMode: "override",
  localGitIdentity: { userName: "", userEmail: "", detected: false },
  gitUserName: "",
  gitUserEmail: "",
  dockerfile: "",
  imageTag: "",
  allowUserNamespaces: false,
  primaryNetwork: "",
  primaryGwPriority: "",
  additionalNetworks: [],
};

describe("buildProfileConfig Sprites API URL", () => {
  it("stores a trimmed URL for Sprites profiles", () => {
    expect(buildProfileConfig({ ...base, spritesApiUrl: " https://replica " })).toEqual({
      sprites_api_url: "https://replica",
    });
  });

  it("omits an empty URL and non-Sprites profiles", () => {
    expect(buildProfileConfig(base)).toBeUndefined();
    expect(
      buildProfileConfig({ ...base, isSprites: false, spritesApiUrl: "https://replica" }),
    ).toBeUndefined();
  });
});
