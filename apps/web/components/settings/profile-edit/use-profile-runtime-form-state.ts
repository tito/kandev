"use client";

import { useCallback, useState } from "react";
import { isSSHReclaimEnabled } from "@/components/settings/ssh-task-dir-reclamation-card";
import {
  parseKubernetesProfileConfig,
  type KubernetesProfileConfigForm,
} from "@/components/settings/kubernetes-config";
import { getExecutorProfileRuntimeFlags } from "@/components/settings/profile-edit/serialize-executor-config";
import { parseSpritesApiUrl } from "@/components/settings/profile-edit/sprites-api-url";
import type { Executor, ExecutorProfile } from "@/lib/types/http";

export function useProfileRuntimeFormState(executor: Executor, profile: ExecutorProfile) {
  const flags = getExecutorProfileRuntimeFlags(executor.type);
  const [dockerfile, setDockerfile] = useState(profile.config?.dockerfile ?? "");
  const [imageTag, setImageTag] = useState(profile.config?.image_tag ?? "");
  const [sshShell, setSshShell] = useState(profile.config?.ssh_shell ?? "");
  const [spritesApiUrl, setSpritesApiUrl] = useState(() => parseSpritesApiUrl(profile.config));
  const [sshReclaimTaskDir, setSshReclaimTaskDir] = useState(() =>
    isSSHReclaimEnabled(profile.config),
  );
  const [kubernetesProfile, setKubernetesProfile] = useState<KubernetesProfileConfigForm>(() =>
    parseKubernetesProfileConfig(profile.config),
  );

  const resetRuntime = useCallback(() => {
    setDockerfile(profile.config?.dockerfile ?? "");
    setImageTag(profile.config?.image_tag ?? "");
    setSshShell(profile.config?.ssh_shell ?? "");
    setSpritesApiUrl(parseSpritesApiUrl(profile.config));
    setSshReclaimTaskDir(isSSHReclaimEnabled(profile.config));
    setKubernetesProfile(parseKubernetesProfileConfig(profile.config));
  }, [profile.config]);

  return {
    dockerfile,
    setDockerfile,
    imageTag,
    setImageTag,
    sshShell,
    setSshShell,
    spritesApiUrl,
    setSpritesApiUrl,
    sshReclaimTaskDir,
    setSshReclaimTaskDir,
    kubernetesProfile,
    setKubernetesProfile,
    isRemote: flags.isRemote,
    isDocker: flags.isDocker,
    isSprites: flags.isSprites,
    isSSH: executor.type === "ssh",
    isKubernetes: flags.isKubernetes,
    resetRuntime,
  };
}
