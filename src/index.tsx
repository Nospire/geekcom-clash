import {
  ButtonItem,
  Dropdown,
  DropdownItem,
  DropdownOption,
  Field,
  Navigation,
  PanelSection,
  PanelSectionRow,
  Router,
  SidebarNavigation,
  staticClasses,
  ToggleField,
} from "@decky/ui";
import {
  addEventListener,
  removeEventListener,
  definePlugin,
  routerHook,
  toaster
} from "@decky/api";

import { FC, useEffect, useState } from "react";
import { t } from 'i18next';

import { About, Import, Manage, Settings, Upgrade } from "./pages";
import { backend, ClashMode, Config } from "./backend";
import { Traffic, streamTraffic } from "./backend/core";
import { FullWidthFieldScope, IconButton, RowField } from "./components";
import { localizationManager, L } from "./i18n";
import { BRAND } from "./branding";
import { DeckyClashIcon } from "./global";
import { FaPencilAlt, FaRedoAlt } from "react-icons/fa";

// Kept between openings of the panel, so that it does not flash empty. The truth
// is the config on disk, which the desktop window changes too.
let lastConfig: Config | null = null;
let lastSubscriptions: Record<string, string> = {};

const openPage = (page: string) => {
  Router.CloseSideMenus();
  Navigation.Navigate(`/decky-clash/${page}`);
};

const toast = (title: string, body: string) =>
  toaster.toast({ title, body, icon: <DeckyClashIcon /> });

const formatSpeed = (value: number) => {
  const units = [t(L.UNIT_B), t(L.UNIT_KB), t(L.UNIT_MB)];
  let index = 0;
  while (value >= 1000 && index < units.length - 1) {
    value /= 1000;
    index++;
  }
  return `${value.toFixed(index === 0 || value >= 100 ? 0 : 1)} ${units[index]}`;
};

const Content: FC<{}> = ({ }) => {
  const [config, setConfig] = useState<Config | null>(lastConfig);
  const [subscriptions, setSubscriptions] = useState(lastSubscriptions);
  const [nodes, setNodes] = useState<DropdownOption[]>([]);
  const [node, setNode] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [traffic, setTraffic] = useState<Traffic | null>(null);

  const refresh = async () => {
    const [newConfig, subs, servers] = await Promise.all([
      backend.getConfig(), backend.getSubscriptionList(), backend.getNodes(),
    ]);
    lastConfig = newConfig;
    lastSubscriptions = subs;
    setConfig(newConfig);
    setSubscriptions(subs);
    setNodes(servers.members.map((name) => ({
      label: name === "GEEKCOM-AUTO" ? t(L.NODE_AUTO) : name,
      data: name,
    })));
    setNode(servers.current);
  };

  // Every action ends with a fresh look at what really happened.
  const run = async (action: () => Promise<unknown>) => {
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      await refresh().catch(console.error);
      setBusy(false);
    }
  };

  useEffect(() => {
    refresh().catch(console.error);
    const onExit = () => { refresh().catch(console.error); };
    addEventListener("core_exit", onExit);
    addEventListener("sub_update", onExit);
    return () => {
      removeEventListener("core_exit", onExit);
      removeEventListener("sub_update", onExit);
    };
  }, []);

  const running = config?.status ?? false;
  const port = config?.controller_port;
  const secret = config?.secret;
  useEffect(() => {
    setTraffic(null);
    if (!running || !port || secret === undefined)
      return;
    const controller = new AbortController();
    streamTraffic(port, secret, controller.signal, setTraffic).catch((e) => {
      if (!controller.signal.aborted)
        console.error(e);
    });
    return () => controller.abort();
  }, [running, port, secret]);

  if (!config)
    return <PanelSection>{t(L.LOADING)}</PanelSection>;

  if (Object.keys(subscriptions).length === 0)
    return (
      <PanelSection>
        <div style={{ margin: "4px 0 8px" }}>{t(L.NO_SUBSCRIPTIONS)}</div>
        <PanelSectionRow>
          <ButtonItem layout="below" onClick={() => openPage("import")}>
            {t(L.ADD_SUBSCRIPTION)}
          </ButtonItem>
        </PanelSectionRow>
      </PanelSection>
    );

  return (
    <FullWidthFieldScope>
      <PanelSection>
        <PanelSectionRow>
          <ToggleField
            label="VPN"
            description={error || (busy ? t(L.LOADING) :
              running ? t(L.VPN_ON) : config.current ? t(L.VPN_OFF) : t(L.SELECT_SUBSCRIPTION))}
            checked={running}
            disabled={busy || (!config.current && !running)}
            onChange={(value: boolean) => run(async () => {
              setConfig({ ...config, status: value });
              const [ok, message] = await backend.setCoreStatus(value);
              if (!ok) {
                toast(t(L.VPN_FAILED), message);
                throw new Error(message);
              }
            })}
          />
        </PanelSectionRow>
        <PanelSectionRow>
          <RowField label={t(L.NODE)}>
            <Dropdown
              strDefaultLabel={t(L.SELECT_NODE)}
              rgOptions={nodes}
              selectedOption={node}
              disabled={busy || !config.current}
              onChange={(x) => run(async () => {
                setNode(x.data);
                if (!await backend.setNode(x.data))
                  throw new Error(t(L.NODE_FAILED));
              })}
            />
          </RowField>
        </PanelSectionRow>
        <PanelSectionRow>
          <DropdownItem
            layout="below"
            label={t(L.OUTBOUND_MODE)}
            description={{
              rule: t(L.RULE_DESC), global: t(L.GLOBAL_DESC), direct: t(L.DIRECT_DESC),
            }[config.mode]}
            rgOptions={[
              { label: t(L.RULE), data: "rule" },
              { label: t(L.GLOBAL), data: "global" },
              { label: t(L.DIRECT), data: "direct" },
            ]}
            selectedOption={config.mode}
            disabled={busy}
            onChange={(x) => run(async () => {
              setConfig({ ...config, mode: x.data as ClashMode });
              await backend.setConfigValue("mode", x.data);
            })}
          />
        </PanelSectionRow>
        <PanelSectionRow>
          <RowField label={t(L.SUBSCRIPTION)}>
            <Dropdown
              strDefaultLabel={t(L.SELECT_SUBSCRIPTION)}
              rgOptions={Object.keys(subscriptions).map((name) => ({ label: name, data: name }))}
              selectedOption={config.current}
              disabled={busy}
              onChange={(x) => run(async () => {
                setConfig({ ...config, current: x.data });
                if (await backend.setCurrent(x.data) && running)
                  await backend.restartCore();
              })}
            />
            <IconButton
              disabled={busy || !config.current || subscriptions[config.current]?.startsWith("local://")}
              onClick={() => run(async () => {
                const [ok, message] = await backend.updateSubscription(config.current!);
                toast(ok ? t(L.UPDATE_SUCCESS) : t(L.UPDATE_FAILURE), ok ? config.current! : message);
              })}
            >
              <FaRedoAlt />
            </IconButton>
            <IconButton onClick={() => openPage("manage")}>
              <FaPencilAlt />
            </IconButton>
          </RowField>
        </PanelSectionRow>
        {running && traffic && (
          <PanelSectionRow>
            <Field label={t(L.SPEED)}>
              {`↓ ${formatSpeed(traffic.down)}  ↑ ${formatSpeed(traffic.up)}`}
            </Field>
          </PanelSectionRow>
        )}
        <PanelSectionRow>
          <ButtonItem layout="below" onClick={() => openPage("settings")}>
            {t(L.SETTINGS)}
          </ButtonItem>
        </PanelSectionRow>
      </PanelSection>
    </FullWidthFieldScope>
  );
};

const DeckyPluginRouter: FC = () => {
  return (
    <SidebarNavigation
      title={BRAND.name}
      showTitle
      pages={[
        {
          title: t(L.MANAGE),
          content: <Manage Subscriptions={lastSubscriptions} />,
          route: "/decky-clash/manage",
        },
        {
          title: t(L.IMPORT),
          content: <Import />,
          route: "/decky-clash/import",
        },
        {
          title: t(L.SETTINGS),
          content: <Settings />,
          route: "/decky-clash/settings",
        },
        {
          title: t(L.UPGRADE),
          content: <Upgrade />,
          route: "/decky-clash/upgrade",
        },
        {
          title: t(L.ABOUT),
          content: <About />,
          route: "/decky-clash/about",
        },
      ]}
    />
  );
};

export default definePlugin(() => {
  localizationManager.init();
  routerHook.addRoute("/decky-clash", DeckyPluginRouter);

  addEventListener("core_exit", (code: number) => {
    if (code != 0) {
      toaster.toast({
        title: t(L.CLASH_EXIT_TITLE),
        body: "Code: " + code,
        icon: <DeckyClashIcon />,
      });
    }
  });
  addEventListener("sub_update", (name: string) => {
    toaster.toast({
      title: t(L.DOWNLOAD_SUCCESS),
      body: name,
      icon: <DeckyClashIcon />,
    });
  });
  addEventListener("upgrade_notice", (msg: string) => {
    toaster.toast({
      title: t(L.UPGRADE_AVAILABLE),
      body: msg,
      icon: <DeckyClashIcon />,
      onClick: () => {
        Router.CloseSideMenus();
        Router.Navigate("/decky-clash/upgrade");
      },
    });
  });

  if ((window.localStorage.getItem("decky-clash-auto-check-update") || "true") === "true")
    setTimeout(backend.checkUpdate, 5000);
  if ((window.localStorage.getItem("decky-clash-auto-update-subscription") || "false") === "true")
    setTimeout(backend.updateAllSubscriptions, 5000);

  return {
    // The name shown in various decky menus
    name: BRAND.name,
    // The element displayed at the top of your plugin's menu
    title: <div className={staticClasses.Title}>{BRAND.name}</div>,
    // The content of your plugin's menu
    content: <Content />,
    // The icon displayed in the plugin list
    icon: <DeckyClashIcon />,
    onDismount() {
      routerHook.removeRoute("/decky-clash");
    },
  };
});
