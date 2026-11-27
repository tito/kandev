"use client";

import { Input } from "@kandev/ui/input";
import { useTranslation } from "react-i18next";
import { SettingsField } from "@/components/settings/settings-field";
import { settingsControlClassName } from "@/components/settings/settings-control";
import { isValidSpritesApiUrl, SPRITES_DEFAULT_API_URL } from "./sprites-api-url";

type SpritesApiUrlFieldProps = {
  value: string;
  isDirty: boolean;
  onChange: (value: string) => void;
};

export function SpritesApiUrlField({ value, isDirty, onChange }: SpritesApiUrlFieldProps) {
  const { t } = useTranslation();
  const invalid = !isValidSpritesApiUrl(value);
  return (
    <SettingsField
      label={t("executors:spritesApiUrl")}
      labelProps={{ htmlFor: "sprites-api-url" }}
      helper={t("executors:spritesApiUrlHelp", { defaultUrl: SPRITES_DEFAULT_API_URL })}
      error={invalid ? t("executors:spritesApiUrlInvalid") : undefined}
    >
      <Input
        id="sprites-api-url"
        data-testid="sprites-api-url-input"
        type="url"
        inputMode="url"
        autoComplete="off"
        spellCheck={false}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={SPRITES_DEFAULT_API_URL}
        aria-invalid={invalid}
        data-settings-dirty={isDirty}
        className={settingsControlClassName("text-sm")}
      />
    </SettingsField>
  );
}
