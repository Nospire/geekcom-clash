import { DialogBody, DialogButton, DialogControlsSection, DialogControlsSectionHeader, DropdownItem, Dropdown, Field, Focusable, Navigation, ToggleField } from "@decky/ui";
import { FC, useEffect, useState } from "react";
import { QRCodeCanvas } from "qrcode.react";
import { t } from "i18next";

import { backend, Config, EnhancedMode } from "../backend";
import { ActionButtonItem } from "../components";
import { L, localizationManager } from "../i18n";

export const Settings: FC = () => {
  const [config, setConfig] = useState<Config>();
  const [dashboards, setDashboards] = useState<string[]>([]);
  const [ip, setIP] = useState("");
  const [language, setLanguage] = useState(localizationManager.getStored());

  const refresh = () => backend.getConfig().then(setConfig);
  useEffect(() => {
    refresh();
    backend.getDashboardList().then(setDashboards);
    backend.getIP().then(setIP);
  }, []);

  if (!config)
    return <DialogBody>{t(L.LOADING)}</DialogBody>;

  // The core reads most settings when it starts.
  const set = async (key: keyof Config, value: any, restart = true) => {
    setConfig({ ...config, [key]: value });
    await backend.setConfigValue(key, value);
    if (restart && config.status)
      await backend.restartCore();
    await refresh();
  };

  const panelUrl = (host: string) =>
    `http://${host}:${config.controller_port}/ui/${config.dashboard}/?hostname=${host}&port=${config.controller_port}&secret=${encodeURIComponent(config.secret)}`;

  return (
    <DialogBody>
      <DialogControlsSection>
        <DialogControlsSectionHeader>{t(L.GENERAL)}</DialogControlsSectionHeader>
        <ToggleField
          label={t(L.AUTOSTART)}
          checked={config.autostart}
          onChange={(x) => set("autostart", x, false)}
        />
        <DropdownItem
          label={t(L.LANGUAGE)}
          rgOptions={[
            { label: t(L.LANGUAGE_AUTO), data: "auto" },
            ...localizationManager.getLanguageOptions().map((o) => ({ label: o.label, data: o.key })),
          ]}
          selectedOption={language}
          onChange={async (x) => {
            await localizationManager.setLanguage(x.data);
            setLanguage(x.data);
          }}
        />
      </DialogControlsSection>
      <DialogControlsSection>
        <DialogControlsSectionHeader>{t(L.DASHBOARD)}</DialogControlsSectionHeader>
        <Field label={t(L.DASHBOARD)} description={t(L.DASHBOARD_DESC)}>
          {/* @ts-expect-error */}
          <Focusable style={{ display: "flex", columnGap: "10px" }}>
            <Dropdown
              strDefaultLabel={t(L.SELECT_DASHBOARD)}
              rgOptions={dashboards.map((name) => ({ label: name, data: name }))}
              selectedOption={config.dashboard}
              onChange={(x) => set("dashboard", x.data)}
            />
            <DialogButton
              disabled={!config.status || !config.dashboard}
              onClick={() => Navigation.NavigateToExternalWeb(panelUrl("127.0.0.1"))}
            >
              {t(L.OPEN)}
            </DialogButton>
          </Focusable>
        </Field>
        <ToggleField
          label={t(L.ALLOW_REMOTE_ACCESS)}
          checked={config.allow_remote_access}
          onChange={(x) => set("allow_remote_access", x)}
        />
        {config.allow_remote_access && config.status && config.dashboard && ip && (
          <Field focusable label={
            <QRCodeCanvas value={panelUrl(ip)} size={160} marginSize={2} style={{ display: "block", margin: "8px auto" }} />
          } />
        )}
      </DialogControlsSection>
      <DialogControlsSection>
        <DialogControlsSectionHeader>{t(L.NETWORK)}</DialogControlsSectionHeader>
        <ToggleField
          label={t(L.OVERRIDE_DNS)}
          description={t(L.OVERRIDE_DNS_DESC)}
          checked={config.override_dns}
          onChange={(x) => set("override_dns", x)}
        />
        {config.override_dns && (
          <DropdownItem
            label={t(L.ENHANCED_MODE)}
            rgOptions={[
              { label: "Fake-IP", data: EnhancedMode.FakeIp },
              { label: "Redir-Host", data: EnhancedMode.RedirHost },
            ]}
            selectedOption={config.enhanced_mode}
            onChange={(x) => set("enhanced_mode", x.data)}
          />
        )}
        <ToggleField
          label={t(L.SKIP_STEAM)}
          description={t(L.SKIP_STEAM_DESC)}
          checked={config.skip_steam_download}
          onChange={(x) => set("skip_steam_download", x)}
        />
        <ActionButtonItem layout="inline" label={t(L.KILL_CORE)} onClick={() => backend.killCore().then(refresh)}>
          {t(L.STOP)}
        </ActionButtonItem>
      </DialogControlsSection>
    </DialogBody>
  );
};
